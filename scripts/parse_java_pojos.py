#!/usr/bin/env python3
"""解析 Java 项目的 DTO/VO 字段结构，产出 字段名->类型->中文描述 映射。

识别 Lombok @Data 类里的 private 字段，配合 @ApiModelProperty 的 value 注释。
"""
import json
import os
import re
import sys

JAVA_ROOT = sys.argv[1] if len(sys.argv) > 1 else "/Users/angshy/Documents/boosstudy/tianji-Java"


def find_pojos(root):
    out = []
    for dirpath, _, files in os.walk(root):
        for f in files:
            if re.search(r"(DTO|VO|Form|Query|PageVO|Result)\.java$", f) and "Client" not in f:
                out.append(os.path.join(dirpath, f))
    return out


def parse_fields(path):
    with open(path, encoding="utf-8") as fh:
        src = fh.read()
    # 去掉块注释
    src = re.sub(r"/\*.*?\*/", "", src, flags=re.S)
    # 类名
    cls = ""
    m = re.search(r"class\s+(\w+)", src)
    if m:
        cls = m.group(1)

    fields = []
    # 逐行：找到 @ApiModelProperty 描述 + private 字段
    lines = src.split("\n")
    pending_desc = ""
    for line in lines:
        stripped = line.strip()
        # 收集描述
        dm = re.search(r'@ApiModelProperty\s*\([^)]*value\s*=\s*"([^"]*)"', stripped)
        if dm:
            pending_desc = dm.group(1)
        # 匹配字段声明 private Type name [= default]
        fm = re.search(r"private\s+([\w<>,\[\]\.\s]+?)\s+(\w+)\s*(?:=\s*[^;]+)?;", stripped)
        if fm:
            ftype = re.sub(r"\s+", " ", fm.group(1)).strip()
            fname = fm.group(2)
            # 跳过 static / final / 序列化字段
            if fname == "serialVersionUID" or "static" in ftype:
                pending_desc = ""
                continue
            fields.append({
                "name": fname,
                "type": ftype,
                "desc": pending_desc,
            })
            pending_desc = ""
    return cls, fields


def main():
    pojos = find_pojos(JAVA_ROOT)
    result = {}
    for p in pojos:
        cls, fields = parse_fields(p)
        if cls:
            result[cls] = fields
    print(json.dumps(result, ensure_ascii=False, indent=2), file=sys.stderr if False else sys.stdout)


if __name__ == "__main__":
    main()
