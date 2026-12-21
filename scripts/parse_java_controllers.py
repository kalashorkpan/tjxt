#!/usr/bin/env python3
"""解析天机学堂 Java 项目所有 Controller 接口，输出结构化 JSON。

采用逐行状态机解析，可靠提取：模块/控制器/类路径前缀/HTTP方法/完整路径/
方法名/参数(含注解与类型)/返回类型/鉴权注解。
"""
import json
import os
import re
import sys
from collections import Counter

JAVA_ROOT = sys.argv[1] if len(sys.argv) > 1 else "/Users/angshy/Documents/boosstudy/tianji-Java"

HTTP_ANNO = {
    "GetMapping": "GET", "PostMapping": "POST", "PutMapping": "PUT",
    "DeleteMapping": "DELETE", "PatchMapping": "PATCH",
}
AUTH_ANNO = {"SaCheckLogin", "SaCheckRole", "SaCheckPermission",
             "RequiresPermissions", "RequiresRoles", "RequiresLogin"}


def strip_comments(src):
    src = re.sub(r"/\*.*?\*/", "", src, flags=re.S)
    src = re.sub(r"//[^\n]*", "", src)
    return src


def module_of(path):
    return os.path.relpath(path, JAVA_ROOT).split(os.sep)[0]


def parse_file(path):
    with open(path, encoding="utf-8") as fh:
        raw = fh.read()
    src = strip_comments(raw)
    module = module_of(path)

    # 类级 @RequestMapping("/xxx")
    cls_prefix = ""
    m = re.search(r'@RequestMapping\s*\(\s*(?:value\s*=\s*)?["\']([^"\']*)["\']', src)
    if m:
        cls_prefix = m.group(1)

    # 类级鉴权注解
    cls_auth = [a for a in AUTH_ANNO if "@" + a in src]

    cls_name = ""
    cm = re.search(r"class\s+(\w+)", src)
    if cm:
        cls_name = cm.group(1)

    interfaces = []

    # 逐行扫描：遇到映射注解，收集后续注解直到 public 方法签名，再收集参数到配对括号
    lines = src.split("\n")
    i = 0
    n = len(lines)
    while i < n:
        line = lines[i].strip()
        # 判断是否是映射注解行
        m = re.match(r"@(GetMapping|PostMapping|PutMapping|DeleteMapping|PatchMapping|RequestMapping)\b(.*)$", line)
        if m:
            ann_name = m.group(1)
            ann_rest = m.group(2)
            # 收集该注解可能的多行括号内容
            if "(" in ann_rest and ")" not in ann_rest:
                while i + 1 < n and ")" not in lines[i + 1]:
                    ann_rest += " " + lines[i + 1].strip()
                    i += 1
                ann_rest += " " + lines[i + 1].strip()
                i += 1

            # 解析路径与 method
            # 支持四种写法：
            #   @GetMapping("/x")         @GetMapping("x")
            #   @GetMapping(value="/x")   @GetMapping(path="/x")
            #   @GetMapping(value={"/x"}) @GetMapping({"/x"})
            #   @GetMapping              （无路径，方法签名行用 @RequestMapping 的 method 属性）
            path_val = ""
            pm = re.search(r'(?:value|path)\s*=\s*(?:["\']([^"\']*)["\']|\{\s*["\']([^"\']*)["\']\s*\})', ann_rest)
            if pm:
                path_val = pm.group(1) if pm.group(1) is not None else pm.group(2)
            else:
                # 裸路径：@GetMapping("/xxx") 或 @GetMapping("{id}") —— 括号里直接是字符串
                pm2 = re.match(r'\(\s*["\']([^"\']*)["\']\s*\)', ann_rest)
                if pm2:
                    path_val = pm2.group(1)
            http = HTTP_ANNO.get(ann_name, "ANY")
            if ann_name == "RequestMapping":
                mm = re.search(r"method\s*=\s*(?:RequestMethod\.)?(\w+)", ann_rest)
                http = mm.group(1).upper() if mm else "ANY"

            # 收集后续注解行（@ApiOperation / @RequestBody 等与鉴权），直到 public 方法签名
            method_auth = []
            j = i + 1
            while j < n:
                stripped = lines[j].strip()
                if stripped.startswith("public "):
                    break
                if stripped.startswith("@"):
                    for a in AUTH_ANNO:
                        if "@" + a in stripped:
                            method_auth.append(a)
                j += 1

            # 找到 public 方法签名
            if j < n:
                sig = lines[j]
                sm = re.search(r"public\s+([\w<>,\[\]\.\s]+?)\s+(\w+)\s*\((.*)$", sig)
                if sm:
                    ret_type = sm.group(1).strip()
                    method_name = sm.group(2)
                    # 方法签名的 ( 已打开一层括号，depth 从 1 起算
                    params_raw = sm.group(3)
                    depth = 1 + params_raw.count("(") - params_raw.count(")")
                    k = j + 1
                    while depth > 0 and k < n:
                        params_raw += "\n" + lines[k]
                        depth += lines[k].count("(") - lines[k].count(")")
                        k += 1
                    # 去掉结尾的 ) 及之后内容（方法体花括号）
                    if depth <= 0:
                        idx = params_raw.rfind(")")
                        if idx >= 0:
                            params_raw = params_raw[:idx]

                    params = []
                    for p in split_top_level(params_raw):
                        p = p.strip()
                        if not p:
                            continue
                        annos = re.findall(r"@(\w+)", p)
                        # 剥离注解（含跨行括号内容）：@Name(...) 或 @Name
                        rest = re.sub(r"@\w+\s*(?:\([^)]*\))?", "", p, flags=re.S).strip()
                        rest = re.sub(r"\s+", " ", rest)
                        tm = re.match(r"^([\w<>,\[\]\.\s]+?)\s+(\w+)$", rest)
                        if tm:
                            ptype = tm.group(1).strip()
                            pname = tm.group(2)
                        else:
                            ptype = rest
                            pname = ""
                        params.append({"annotations": annos, "type": ptype, "name": pname})

                    full_path = "/".join(x.strip("/") for x in [cls_prefix, path_val] if x.strip("/"))
                    full_path = "/" + full_path if full_path else "/"

                    interfaces.append({
                        "module": module,
                        "controller": cls_name,
                        "file": os.path.relpath(path, JAVA_ROOT),
                        "http": http,
                        "path": full_path,
                        "method": method_name,
                        "returns": ret_type,
                        "params": params,
                        "auth": list(set(cls_auth + method_auth)),
                    })
                    i = j
        i += 1

    return interfaces


def split_top_level(s):
    """按顶层逗号切分参数，忽略括号/尖括号/引号内的逗号。"""
    parts = []
    depth = 0
    cur = []
    i = 0
    n = len(s)
    in_str = None
    while i < n:
        c = s[i]
        if in_str:
            cur.append(c)
            if c == in_str and (i == 0 or s[i-1] != "\\"):
                in_str = None
            i += 1
            continue
        if c in "\"'":
            in_str = c
            cur.append(c)
        elif c in "([<":
            depth += 1
            cur.append(c)
        elif c in ")]>":
            depth -= 1
            cur.append(c)
        elif c == "," and depth == 0:
            parts.append("".join(cur))
            cur = []
        else:
            cur.append(c)
        i += 1
    if cur:
        parts.append("".join(cur))
    return parts


def main():
    controllers = []
    for dirpath, _, files in os.walk(JAVA_ROOT):
        for f in files:
            if f.endswith("Controller.java") and "SwaggerResource" not in f:
                controllers.append(os.path.join(dirpath, f))
    controllers.sort()

    all_ifaces = []
    for c in controllers:
        all_ifaces.extend(parse_file(c))

    all_ifaces.sort(key=lambda x: (x["module"], x["path"], x["http"]))

    total = len(all_ifaces)
    print(f"共解析 {len(controllers)} 个 Controller，{total} 个接口", file=sys.stderr)
    by_module = Counter(x["module"] for x in all_ifaces)
    by_http = Counter(x["http"] for x in all_ifaces)
    print("\n按模块:", file=sys.stderr)
    for k, v in by_module.most_common():
        print(f"  {k}: {v}", file=sys.stderr)
    print("\n按HTTP方法:", file=sys.stderr)
    for k, v in by_http.most_common():
        print(f"  {k}: {v}", file=sys.stderr)

    print(json.dumps(all_ifaces, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
