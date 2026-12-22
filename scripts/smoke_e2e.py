#!/usr/bin/env python3
"""天机学堂端到端冒烟脚本（不输出 token 等敏感值）。

前置条件：
  1. 基础设施已启动：make up-infra（MySQL/Redis/Etcd/RabbitMQ/DTM）
  2. 数据库已初始化：make init-db（含 db/seed_test_data.sql 种子数据）
  3. 全部 RPC + API 服务已启动：./scripts/start_all.sh all
  4. 本机 mysql 客户端可用，且测试学员 13800000001 / 123456 可登录

覆盖链路：
  登录 → 课程详情 → 加购物车 → 预下单 → 下单(SAGA) → 优惠券核销 →
  申请支付 → 微信支付回调(MSG) → 报名通知(MQ)/课表 → 退款申请/审批/
  Asynq 执行 → 退课表 → 优惠券退还

用法：
  python3 scripts/smoke_e2e.py
  # 退出码 0 表示全部通过，2 表示存在失败项
"""
import json
import subprocess
import sys
import time
import urllib.error
import urllib.request

PHONE = "13800000001"
PASS = "123456"

AUTH = "http://127.0.0.1:8081"
USER = "http://127.0.0.1:8082"
COURSE = "http://127.0.0.1:8086"
TRADE = "http://127.0.0.1:8088"
PAY = "http://127.0.0.1:8087"
LEARNING = "http://127.0.0.1:8090"
PROMOTION = "http://127.0.0.1:8092"

results = []


def record(step, ok, detail=""):
    results.append((step, ok, detail))
    print(("  [PASS] " if ok else "  [FAIL] ") + step + ((" -> " + str(detail)) if detail else ""))


def http(method, url, body=None, token=None, timeout=15):
    data = None
    headers = {"Content-Type": "application/json"}
    if body is not None:
        data = json.dumps(body).encode()
    if token:
        headers["authorization"] = token
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            raw = r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
    try:
        return json.loads(raw)
    except Exception:
        return {"_raw": raw}


def ok(resp):
    if isinstance(resp, dict) and resp.get("code") == 200:
        return True
    # 部分 void 接口使用 httpx.Ok，响应体为空
    if isinstance(resp, dict) and resp.get("_raw", None) == "":
        return True
    return False


def data_of(resp):
    if isinstance(resp, dict):
        return resp.get("data")
    return resp


def mysql(sql):
    out = subprocess.run(
        ["mysql", "-h127.0.0.1", "-P3306", "-uroot", "-proot", "-N", "-e", sql],
        capture_output=True, text=True,
    )
    return out.stdout.strip(), out.stderr.strip()


# ---------- 0. 准备：将种子用户券归属到测试学员 ----------
uid, _ = mysql("SELECT id FROM tj_user.user WHERE cell_phone='%s' LIMIT 1" % PHONE)
if not uid:
    print("测试学员不存在，先注册")
    http("POST", USER + "/students/register", {"cellPhone": PHONE, "password": PASS})
    uid, _ = mysql("SELECT id FROM tj_user.user WHERE cell_phone='%s' LIMIT 1" % PHONE)
print("测试学员 ID:", uid)
mysql("UPDATE tj_promotion.user_coupon SET user_id=%s, status=1, used_time=NULL WHERE id=3001" % uid)

# ---------- 1. 登录 ----------
print("\n[1] 登录")
resp = http("POST", AUTH + "/accounts/login", {"cellPhone": PHONE, "password": PASS})
token = data_of(resp)
record("登录签发 token", ok(resp) and isinstance(token, str) and len(token) > 100,
       "token_len=%d" % (len(token) if isinstance(token, str) else -1))
if not token:
    sys.exit(1)

# ---------- 2. 课程查询 ----------
print("\n[2] 课程查询")
resp = http("GET", COURSE + "/course/1001", token=token)
c = data_of(resp) or {}
cid = c.get("id") or c.get("courseId")
record("查询课程详情 1001", ok(resp) and str(cid) == "1001", "name=%s" % c.get("name"))

# ---------- 3. 加购物车 ----------
print("\n[3] 购物车")
resp = http("POST", TRADE + "/carts", {"courseId": 1001}, token=token)
cart_ok = ok(resp) or "已存在" in str(resp.get("msg", "")) or "购物车" in str(resp.get("msg", ""))
record("加入购物车", cart_ok, "msg=%s" % resp.get("msg"))
resp = http("GET", TRADE + "/carts", token=token)
carts = data_of(resp) or []
record("查询购物车", ok(resp) and len(carts) >= 1, "count=%d" % len(carts))

# ---------- 4. 预下单 ----------
print("\n[4] 预下单 + 下单(SAGA)")
resp = http("GET", TRADE + "/orders/prePlaceOrder?courseIds=1001", token=token)
pre = data_of(resp) or {}
order_id = pre.get("orderId")
record("预下单", ok(resp) and bool(order_id),
       "orderId=%s total=%s discounts=%d" % (order_id, pre.get("totalAmount"), len(pre.get("discounts") or [])))

# ---------- 5. 提交订单（含优惠券）----------
resp = http("POST", TRADE + "/orders/placeOrder",
            {"courseIds": [1001], "couponIds": [3001], "orderId": order_id}, token=token)
placed = data_of(resp) or {}
record("提交订单(含优惠券)", ok(resp), "payAmount=%s status=%s" % (placed.get("payAmount"), placed.get("status")))

# SAGA 异步：轮询订单落库
order_ready = False
order_detail = None
for i in range(15):
    time.sleep(1)
    r = http("GET", TRADE + "/orders/%s" % order_id, token=token)
    if ok(r):
        order_detail = data_of(r) or {}
        order_ready = True
        break
record("SAGA 订单落库", order_ready,
       "status=%s realAmount=%s discount=%s" % ((order_detail or {}).get("status"), (order_detail or {}).get("realAmount"), (order_detail or {}).get("discountAmount")))

# 校验优惠券已核销（status=2 已使用）
if order_ready:
    st, _ = mysql("SELECT status FROM tj_promotion.user_coupon WHERE id=3001")
    record("优惠券核销", st == "2", "user_coupon.status=%s" % st)

# ---------- 6. 申请支付 ----------
print("\n[6] 申请支付")
resp = http("POST", TRADE + "/pay/order", {"orderId": order_id, "payChannelCode": "wx_pay"}, token=token)
pay_url = data_of(resp)
record("申请支付单", ok(resp) and isinstance(pay_url, str) and "mock://" in pay_url, "payUrl=%s" % pay_url)

_line, _ = mysql("SELECT pay_order_no, amount FROM tj_pay.pay_order WHERE biz_order_no=%s LIMIT 1" % order_id)
pay_order_no, amount = _line.split()
print("  pay_order_no=%s amount=%s" % (pay_order_no, amount))

# ---------- 7. 模拟支付回调(MSG 事务) ----------
print("\n[7] 支付回调(MSG: 本地更新 + 可靠通知 trade)")
resp = http("POST", PAY + "/notify/wxPay", {
    "out_trade_no": pay_order_no,
    "amount": int(amount),
    "success_time": time.strftime("%Y-%m-%dT%H:%M:%S+08:00"),
    "event_type": "TRANSACTION.SUCCESS",
})
notify_ok = (resp == "success") or (isinstance(resp, dict) and str(data_of(resp)).lower() == "success")
record("微信支付回调", notify_ok, "resp=%s" % (data_of(resp) if isinstance(resp, dict) else resp))

# 轮询支付单状态 + 订单状态
paid = False
pay_st = order_st = ""
for i in range(20):
    time.sleep(1)
    pay_st, _ = mysql("SELECT status FROM tj_pay.pay_order WHERE biz_order_no=%s" % order_id)
    order_st, _ = mysql("SELECT status FROM tj_trade.`order` WHERE id=%s" % order_id)
    if pay_st == "3" and order_st == "2":
        paid = True
        break
record("支付单成功 + 订单已支付", paid, "pay_order.status=%s order.status=%s" % (pay_st, order_st))

# ---------- 8. 报名通知(MQ) -> 学习课表 ----------
print("\n[8] 报名通知(MQ) -> 课表")
lesson_ok = False
lesson_cnt = ""
for i in range(15):
    time.sleep(1)
    lesson_cnt, _ = mysql("SELECT COUNT(*) FROM tj_learning.learning_lesson WHERE user_id=%s AND course_id=1001" % uid)
    if lesson_cnt and int(lesson_cnt) >= 1:
        lesson_ok = True
        break
record("课表生成(learning_lesson)", lesson_ok, "rows=%s" % lesson_cnt)
resp = http("GET", LEARNING + "/lessons/1001", token=token)
record("查询课表接口", ok(resp))

# ---------- 9. 退款链路 ----------
print("\n[9] 退款申请 -> 审批 -> Asynq 执行")
detail_id, _ = mysql("SELECT id FROM tj_trade.order_detail WHERE order_id=%s LIMIT 1" % order_id)
resp = http("POST", TRADE + "/refund-apply", {"orderDetailId": int(detail_id), "reason": "冒烟测试退款"}, token=token)
record("提交退款申请", ok(resp), "orderDetailId=%s" % detail_id)
apply_id, _ = mysql("SELECT id FROM tj_trade.refund_apply WHERE order_detail_id=%s ORDER BY id DESC LIMIT 1" % detail_id)
resp = http("PUT", TRADE + "/refund-apply/approval", {"id": int(apply_id), "agree": True}, token=token)
record("审批同意退款", ok(resp), "applyId=%s" % apply_id)

refund_done = False
apply_st = lesson_after = ""
for i in range(70):
    time.sleep(1)
    apply_st, _ = mysql("SELECT status FROM tj_trade.refund_apply WHERE id=%s" % apply_id)
    lesson_after, _ = mysql("SELECT COUNT(*) FROM tj_learning.learning_lesson WHERE user_id=%s AND course_id=1001" % uid)
    if apply_st == "5" and lesson_after == "0":
        refund_done = True
        break
record("Asynq 退款任务执行", refund_done, "apply.status=%s lesson_rows=%s" % (apply_st, lesson_after))

# 优惠券退还（退款成功后回到未使用）
if refund_done:
    cst, _ = mysql("SELECT status FROM tj_promotion.user_coupon WHERE id=3001")
    record("退款后优惠券退还", cst == "1", "user_coupon.status=%s" % cst)

# ---------- 汇总 ----------
print("\n================ 冒烟结果汇总 ================")
passed = sum(1 for _, o, _ in results if o)
for step, o, detail in results:
    print("%s %s" % ("PASS" if o else "FAIL", step))
print("通过 %d / %d" % (passed, len(results)))
sys.exit(0 if passed == len(results) else 2)
