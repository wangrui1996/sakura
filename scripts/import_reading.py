#!/usr/bin/env python3
"""导入一个阅读专项 Excel：python import_reading.py <xlsx路径>"""
import sys
from _import_common import run_import

if __name__ == "__main__":
    raise SystemExit(run_import("reading", sys.argv[1:]))
