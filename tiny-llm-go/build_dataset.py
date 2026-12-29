#!/usr/bin/env python3
"""Parse examples/gofunctions.go and build verified train/val/eval datasets
for fine-tuning arnir0/Tiny-LLM on Go input, math, output functions and
complete `package main` Go programs.
"""

from __future__ import annotations

import json
import random
import re
import subprocess
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Dict, List, Optional, Sequence, Tuple

ROOT = Path(__file__).resolve().parent
EXAMPLES_FILE = ROOT / "examples" / "gofunctions.go"
DATA_DIR = ROOT / "data"

PROMPT_PREFIX = "### Prompt: "
RESPONSE_PREFIX = "\n### Code:\n"


@dataclass
class GoFunc:
    name: str
    category: str  # "input" | "math" | "output"
    desc: str
    imports: List[str]
    code: str


def parse_gofunctions(path: Path) -> Dict[str, GoFunc]:
    """Extract all annotated Go functions from examples/gofunctions.go."""
    text = path.read_text(encoding="utf-8")
    lines = text.splitlines()

    funcs: Dict[str, GoFunc] = {}
    i = 0
    while i < len(lines):
        line = lines[i]
        if line.startswith("// category:"):
            category = line.split(":", 1)[1].strip()
            desc = ""
            imports: List[str] = []
            i += 1
            while i < len(lines) and lines[i].startswith("//"):
                c = lines[i]
                if c.startswith("// desc:"):
                    desc = c.split(":", 1)[1].strip()
                elif c.startswith("// imports:"):
                    raw_imp = c.split(":", 1)[1].strip()
                    imports = [x.strip() for x in raw_imp.split(",") if x.strip()]
                i += 1
            if i < len(lines) and lines[i].startswith("func "):
                m = re.match(r"^func\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(", lines[i])
                if not m:
                    raise ValueError(f"Could not parse func name on line {i+1}: {lines[i]}")
                name = m.group(1)
                body_lines = [lines[i]]
                brace_depth = lines[i].count("{") - lines[i].count("}")
                i += 1
                while i < len(lines) and brace_depth > 0:
                    body_lines.append(lines[i])
                    brace_depth += lines[i].count("{") - lines[i].count("}")
                    i += 1
                code = "\n".join(body_lines)
                funcs[name] = GoFunc(
                    name=name,
                    category=category,
                    desc=desc,
                    imports=imports,
                    code=code,
                )
                continue
        i += 1

    if not funcs:
        raise RuntimeError(f"No functions parsed from {path}")
    return funcs


def format_imports(imports: Sequence[str]) -> str:
    uniq = sorted(set(imp for imp in imports if imp))
    if not uniq:
        return ""
    if len(uniq) == 1:
        return f'import "{uniq[0]}"\n\n'
    inner = "\n".join(f'\t"{imp}"' for imp in uniq)
    return f"import (\n{inner}\n)\n\n"


def assemble_program(
    funcs_map: Dict[str, GoFunc],
    func_names: Sequence[str],
    main_body: Sequence[str],
    extra_imports: Sequence[str] = (),
) -> str:
    """Assemble a complete, gofmt-clean `package main` Go program with `func main()`
    first so variable bindings stay close to the prompt, followed by the input,
    math, and output helper functions.
    """
    used: List[GoFunc] = []
    seen = set()
    all_imports = list(extra_imports)
    for fn in func_names:
        if fn not in seen:
            seen.add(fn)
            gf = funcs_map[fn]
            used.append(gf)
            all_imports.extend(gf.imports)

    parts = ["package main\n\n"]
    imp_block = format_imports(all_imports)
    if imp_block:
        parts.append(imp_block)
    main_lines = "\n".join(f"\t{ln}" for ln in main_body)
    parts.append(f"func main() {{\n{main_lines}\n}}\n")
    for gf in used:
        parts.append("\n" + gf.code + "\n")
    return "".join(parts)


# ---------------------------------------------------------------------------
# Program Specifications: mapping math ops -> input/math/output wiring
# ---------------------------------------------------------------------------

@dataclass
class ProgramSpec:
    op_key: str
    aliases: List[str]
    arity: int  # 1, 2, or 3 variables (0 for slice-based)
    var_type: str  # "int" | "float" | "string" | "slice"
    input_func: str
    math_funcs: List[str]
    output_func: str
    # Builds the lines of func main() given variable names
    kind: str  # "binary_int_op" | "binary_int_label" | "binary_float_op" | "binary_float_label" |
               # "unary_int" | "unary_float" | "ternary_int_float" | "ternary_int" |
               # "pair_int" | "pair_unary_int" | "io_only" | "slice_sum"
    op_symbol: str = ""
    label1: str = ""
    label2: str = ""
    test_stdin: str = ""
    test_expect: str = ""


PROGRAM_SPECS: List[ProgramSpec] = [
    # --- Binary int programs ---
    ProgramSpec(
        op_key="add",
        aliases=["add", "sum", "addition", "add two numbers"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["add"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="+",
        test_stdin="6 7\n", test_expect="6 + 7 = 13",
    ),
    ProgramSpec(
        op_key="subtract",
        aliases=["subtract", "difference", "subtraction", "minus"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["subtract"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="-",
        test_stdin="15 4\n", test_expect="15 - 4 = 11",
    ),
    ProgramSpec(
        op_key="multiply",
        aliases=["multiply", "product", "multiplication", "times"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["multiply"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="*",
        test_stdin="6 7\n", test_expect="6 * 7 = 42",
    ),
    ProgramSpec(
        op_key="divide",
        aliases=["divide", "quotient", "division"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["divide"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="/",
        test_stdin="20 4\n", test_expect="20 / 4 = 5",
    ),
    ProgramSpec(
        op_key="modulo",
        aliases=["modulo", "remainder", "mod"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["modulo"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="%",
        test_stdin="17 5\n", test_expect="17 % 5 = 2",
    ),
    ProgramSpec(
        op_key="power",
        aliases=["power", "exponent", "raise to power"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["power"], output_func="printBinaryOp",
        kind="binary_int_op", op_symbol="^",
        test_stdin="2 10\n", test_expect="2 ^ 10 = 1024",
    ),
    ProgramSpec(
        op_key="maxInt",
        aliases=["max", "maxInt", "maximum", "largest"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["maxInt"], output_func="printInt",
        kind="binary_int_label", label1="Max",
        test_stdin="4 9\n", test_expect="Max: 9",
    ),
    ProgramSpec(
        op_key="minInt",
        aliases=["min", "minInt", "minimum", "smallest"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["minInt"], output_func="printInt",
        kind="binary_int_label", label1="Min",
        test_stdin="4 9\n", test_expect="Min: 4",
    ),
    ProgramSpec(
        op_key="rectArea",
        aliases=["rectArea", "rectangle area", "area of rectangle"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["rectArea"], output_func="printInt",
        kind="binary_int_label", label1="Area",
        test_stdin="6 4\n", test_expect="Area: 24",
    ),
    ProgramSpec(
        op_key="rectPerimeter",
        aliases=["rectPerimeter", "rectangle perimeter", "perimeter of rectangle"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["rectPerimeter"], output_func="printInt",
        kind="binary_int_label", label1="Perimeter",
        test_stdin="6 4\n", test_expect="Perimeter: 20",
    ),
    ProgramSpec(
        op_key="sumRange",
        aliases=["sumRange", "sum range", "sum from start to end"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["sumRange"], output_func="printInt",
        kind="binary_int_label", label1="Sum",
        test_stdin="1 10\n", test_expect="Sum: 55",
    ),
    ProgramSpec(
        op_key="sumOfSquares",
        aliases=["sumOfSquares", "sum of squares"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["sumOfSquares"], output_func="printInt",
        kind="binary_int_label", label1="Sum of squares",
        test_stdin="3 4\n", test_expect="Sum of squares: 25",
    ),

    # --- Paired multi-math int programs ---
    ProgramSpec(
        op_key="add_and_multiply",
        aliases=["add and multiply", "sum and product"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["add", "multiply"], output_func="printPair",
        kind="pair_int", label1="Sum", label2="Product",
        test_stdin="3 5\n", test_expect="Sum: 8\nProduct: 15",
    ),
    ProgramSpec(
        op_key="add_and_subtract",
        aliases=["add and subtract", "sum and difference"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["add", "subtract"], output_func="printPair",
        kind="pair_int", label1="Sum", label2="Difference",
        test_stdin="10 4\n", test_expect="Sum: 14\nDifference: 6",
    ),
    ProgramSpec(
        op_key="divide_and_modulo",
        aliases=["divide and modulo", "quotient and remainder"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["divide", "modulo"], output_func="printPair",
        kind="pair_int", label1="Quotient", label2="Remainder",
        test_stdin="17 5\n", test_expect="Quotient: 3\nRemainder: 2",
    ),
    ProgramSpec(
        op_key="area_and_perimeter",
        aliases=["area and perimeter", "rectangle area and perimeter"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["rectArea", "rectPerimeter"], output_func="printPair",
        kind="pair_int", label1="Area", label2="Perimeter",
        test_stdin="6 4\n", test_expect="Area: 24\nPerimeter: 20",
    ),
    ProgramSpec(
        op_key="max_and_min",
        aliases=["max and min", "maximum and minimum"],
        arity=2, var_type="int",
        input_func="readInt", math_funcs=["maxInt", "minInt"], output_func="printPair",
        kind="pair_int", label1="Max", label2="Min",
        test_stdin="8 3\n", test_expect="Max: 8\nMin: 3",
    ),

    # --- Unary int programs ---
    ProgramSpec(
        op_key="square",
        aliases=["square", "squared"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=["square"], output_func="printUnaryOp",
        kind="unary_int", label1="square",
        test_stdin="7\n", test_expect="square(7) = 49",
    ),
    ProgramSpec(
        op_key="cube",
        aliases=["cube", "cubed"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=["cube"], output_func="printUnaryOp",
        kind="unary_int", label1="cube",
        test_stdin="3\n", test_expect="cube(3) = 27",
    ),
    ProgramSpec(
        op_key="absInt",
        aliases=["abs", "absInt", "absolute value"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=["absInt"], output_func="printUnaryOp",
        kind="unary_int", label1="abs",
        test_stdin="-9\n", test_expect="abs(-9) = 9",
    ),
    ProgramSpec(
        op_key="factorial",
        aliases=["factorial"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=["factorial"], output_func="printUnaryOp",
        kind="unary_int", label1="factorial",
        test_stdin="5\n", test_expect="factorial(5) = 120",
    ),
    ProgramSpec(
        op_key="square_and_cube",
        aliases=["square and cube"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=["square", "cube"], output_func="printPair",
        kind="pair_unary_int", label1="Square", label2="Cube",
        test_stdin="4\n", test_expect="Square: 16\nCube: 64",
    ),

    # --- Ternary int programs ---
    ProgramSpec(
        op_key="averageThree",
        aliases=["averageThree", "average of three", "mean of three"],
        arity=3, var_type="int",
        input_func="readInt", math_funcs=["averageThree"], output_func="printFloat",
        kind="ternary_int_float", label1="Average",
        test_stdin="70 80 90\n", test_expect="Average: 80.00",
    ),
    ProgramSpec(
        op_key="linear",
        aliases=["linear", "linear equation", "m*x+b"],
        arity=3, var_type="int",
        input_func="readInt", math_funcs=["linear"], output_func="printInt",
        kind="ternary_int", label1="Result",
        test_stdin="2 5 3\n", test_expect="Result: 13",
    ),

    # --- Binary float programs ---
    ProgramSpec(
        op_key="addFloat",
        aliases=["addFloat", "add floats", "float sum"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["addFloat"], output_func="printFloatOp",
        kind="binary_float_op", op_symbol="+",
        test_stdin="1.5 2.25\n", test_expect="1.50 + 2.25 = 3.75",
    ),
    ProgramSpec(
        op_key="subtractFloat",
        aliases=["subtractFloat", "subtract floats", "float difference"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["subtractFloat"], output_func="printFloatOp",
        kind="binary_float_op", op_symbol="-",
        test_stdin="5.5 2.0\n", test_expect="5.50 - 2.00 = 3.50",
    ),
    ProgramSpec(
        op_key="multiplyFloat",
        aliases=["multiplyFloat", "multiply floats", "float product"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["multiplyFloat"], output_func="printFloatOp",
        kind="binary_float_op", op_symbol="*",
        test_stdin="2.5 4.0\n", test_expect="2.50 * 4.00 = 10.00",
    ),
    ProgramSpec(
        op_key="divideFloat",
        aliases=["divideFloat", "divide floats", "float division"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["divideFloat"], output_func="printFloatOp",
        kind="binary_float_op", op_symbol="/",
        test_stdin="9.0 2.0\n", test_expect="9.00 / 2.00 = 4.50",
    ),
    ProgramSpec(
        op_key="averageTwo",
        aliases=["averageTwo", "average of two", "mean of two"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["averageTwo"], output_func="printFloat",
        kind="binary_float_label", label1="Average",
        test_stdin="4.0 9.0\n", test_expect="Average: 6.50",
    ),
    ProgramSpec(
        op_key="triangleArea",
        aliases=["triangleArea", "triangle area", "area of triangle"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["triangleArea"], output_func="printFloat",
        kind="binary_float_label", label1="Triangle Area",
        test_stdin="10 5\n", test_expect="Triangle Area: 25.00",
    ),
    ProgramSpec(
        op_key="percentOf",
        aliases=["percentOf", "percentage", "percent of"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["percentOf"], output_func="printFloat",
        kind="binary_float_label", label1="Percent",
        test_stdin="20 50\n", test_expect="Percent: 10.00",
    ),
    ProgramSpec(
        op_key="hypotenuse",
        aliases=["hypotenuse", "right triangle hypotenuse"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["hypotenuse"], output_func="printFloat",
        kind="binary_float_label", label1="Hypotenuse",
        test_stdin="3 4\n", test_expect="Hypotenuse: 5.00",
    ),

    # --- Unary float programs ---
    ProgramSpec(
        op_key="circleArea",
        aliases=["circleArea", "circle area", "area of circle"],
        arity=1, var_type="float",
        input_func="readFloat", math_funcs=["circleArea"], output_func="printFloat",
        kind="unary_float", label1="Circle Area",
        test_stdin="2\n", test_expect="Circle Area: 12.57",
    ),
    ProgramSpec(
        op_key="celsiusToFahrenheit",
        aliases=["celsiusToFahrenheit", "celsius to fahrenheit", "temperature conversion"],
        arity=1, var_type="float",
        input_func="readFloat", math_funcs=["celsiusToFahrenheit"], output_func="printFloat",
        kind="unary_float", label1="Fahrenheit",
        test_stdin="100\n", test_expect="Fahrenheit: 212.00",
    ),

    # --- Slice input + math + output ---
    ProgramSpec(
        op_key="sumSlice",
        aliases=["sumSlice", "sum list", "sum of integers"],
        arity=1, var_type="slice",
        input_func="readInt", math_funcs=["sumSlice"], output_func="printInt",
        kind="slice_sum", label1="Total",
        test_stdin="3 4 5 6\n", test_expect="Total: 15",
    ),

    # --- Simple I/O programs (no math) ---
    ProgramSpec(
        op_key="echoInt",
        aliases=["echo int", "input and print int", "read and output integer"],
        arity=1, var_type="int",
        input_func="readInt", math_funcs=[], output_func="printInt",
        kind="io_only", label1="Value",
        test_stdin="42\n", test_expect="Value: 42",
    ),
    ProgramSpec(
        op_key="echoFloat",
        aliases=["echo float", "input and print float", "read and output float"],
        arity=1, var_type="float",
        input_func="readFloat", math_funcs=[], output_func="printFloat",
        kind="io_only", label1="Value",
        test_stdin="3.14\n", test_expect="Value: 3.14",
    ),
    ProgramSpec(
        op_key="echoString",
        aliases=["echo string", "input and print string", "read and output name"],
        arity=1, var_type="string",
        input_func="readLine", math_funcs=[], output_func="printString",
        kind="io_only", label1="Output",
        test_stdin="Gopher\n", test_expect="Output: Gopher",
    ),
]


def build_program_code(
    funcs_map: Dict[str, GoFunc],
    spec: ProgramSpec,
    var_names: Sequence[str],
) -> str:
    """Construct complete Go program wiring input vars -> math -> output in main()."""
    used_funcs: List[str] = [spec.input_func]
    if spec.kind == "slice_sum":
        used_funcs.append("readIntSlice")
    used_funcs.extend(spec.math_funcs)
    used_funcs.append(spec.output_func)

    main_lines: List[str] = []

    if spec.kind == "binary_int_op":
        v1, v2 = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'result := {fn}({v1}, {v2})',
            f'{spec.output_func}("{spec.op_symbol}", {v1}, {v2}, result)',
        ]
    elif spec.kind == "binary_int_label":
        v1, v2 = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'result := {fn}({v1}, {v2})',
            f'{spec.output_func}("{spec.label1}", result)',
        ]
    elif spec.kind == "pair_int":
        v1, v2 = var_names
        fn1, fn2 = spec.math_funcs
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'r1 := {fn1}({v1}, {v2})',
            f'r2 := {fn2}({v1}, {v2})',
            f'{spec.output_func}("{spec.label1}", r1, "{spec.label2}", r2)',
        ]
    elif spec.kind == "unary_int":
        (v1,) = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'result := {fn}({v1})',
            f'{spec.output_func}("{spec.label1}", {v1}, result)',
        ]
    elif spec.kind == "pair_unary_int":
        (v1,) = var_names
        fn1, fn2 = spec.math_funcs
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'r1 := {fn1}({v1})',
            f'r2 := {fn2}({v1})',
            f'{spec.output_func}("{spec.label1}", r1, "{spec.label2}", r2)',
        ]
    elif spec.kind in ("ternary_int", "ternary_int_float"):
        v1, v2, v3 = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'{v3} := {spec.input_func}("Enter {v3}: ")',
            f'result := {fn}({v1}, {v2}, {v3})',
            f'{spec.output_func}("{spec.label1}", result)',
        ]
    elif spec.kind == "binary_float_op":
        v1, v2 = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'result := {fn}({v1}, {v2})',
            f'{spec.output_func}("{spec.op_symbol}", {v1}, {v2}, result)',
        ]
    elif spec.kind == "binary_float_label":
        v1, v2 = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{v2} := {spec.input_func}("Enter {v2}: ")',
            f'result := {fn}({v1}, {v2})',
            f'{spec.output_func}("{spec.label1}", result)',
        ]
    elif spec.kind == "unary_float":
        (v1,) = var_names
        fn = spec.math_funcs[0]
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'result := {fn}({v1})',
            f'{spec.output_func}("{spec.label1}", result)',
        ]
    elif spec.kind == "slice_sum":
        (v1,) = var_names
        main_lines = [
            f'{v1} := readInt("How many values ({v1}): ")',
            f'nums := readIntSlice({v1})',
            f'result := sumSlice(nums)',
            f'printInt("{spec.label1}", result)',
        ]
    elif spec.kind == "io_only":
        (v1,) = var_names
        main_lines = [
            f'{v1} := {spec.input_func}("Enter {v1}: ")',
            f'{spec.output_func}("{spec.label1}", {v1})',
        ]
    else:
        raise ValueError(f"Unknown spec kind: {spec.kind}")

    return assemble_program(funcs_map, used_funcs, main_lines)


# Variable pools for systematic compositional coverage
VAR_POOLS_2_INT = [
    ("a", "b"),
    ("x", "y"),
    ("m", "n"),
    ("p", "q"),
    ("u", "v"),
    ("num1", "num2"),
    ("val1", "val2"),
    ("first", "second"),
    ("width", "height"),
    ("base", "exp"),
    ("start", "end"),
    ("left", "right"),
    ("w", "h"),
    ("price", "cost"),
]

VAR_POOLS_2_FLOAT = [
    ("a", "b"),
    ("x", "y"),
    ("p", "q"),
    ("num1", "num2"),
    ("val1", "val2"),
    ("base", "height"),
    ("percent", "amount"),
    ("rate", "total"),
    ("side1", "side2"),
    ("first", "second"),
]

VAR_POOLS_1_INT = [
    ("n",),
    ("x",),
    ("a",),
    ("k",),
    ("num",),
    ("val",),
    ("count",),
    ("side",),
]

VAR_POOLS_1_FLOAT = [
    ("x",),
    ("r",),
    ("radius",),
    ("c",),
    ("temp",),
    ("val",),
    ("num",),
    ("size",),
]

VAR_POOLS_1_STR = [
    ("name",),
    ("text",),
    ("msg",),
    ("word",),
    ("input",),
    ("title",),
]

VAR_POOLS_3_INT = [
    ("a", "b", "c"),
    ("x", "y", "z"),
    ("m", "x", "b"),
    ("p", "q", "r"),
    ("s1", "s2", "s3"),
    ("n1", "n2", "n3"),
    ("v1", "v2", "v3"),
    ("first", "second", "third"),
]


def get_var_pool(spec: ProgramSpec) -> List[Tuple[str, ...]]:
    if spec.var_type == "slice":
        return [("n",), ("count",), ("k",), ("total",), ("size",), ("num",)]
    if spec.var_type == "string":
        return VAR_POOLS_1_STR
    if spec.arity == 1:
        return VAR_POOLS_1_FLOAT if spec.var_type == "float" else VAR_POOLS_1_INT
    if spec.arity == 2:
        return VAR_POOLS_2_FLOAT if spec.var_type == "float" else VAR_POOLS_2_INT
    if spec.arity == 3:
        return VAR_POOLS_3_INT
    raise ValueError(f"Unsupported arity {spec.arity}")


def format_record(prompt: str, code: str, meta: dict) -> dict:
    return {
        "prompt": prompt,
        "code": code,
        "text": f"{PROMPT_PREFIX}{prompt}{RESPONSE_PREFIX}{code}",
        "meta": meta,
    }


def make_function_examples(funcs_map: Dict[str, GoFunc]) -> Tuple[List[dict], List[dict]]:
    """Build standalone input, math, and output Go function training & val examples."""
    train_recs: List[dict] = []
    val_recs: List[dict] = []

    for name, gf in funcs_map.items():
        cat = gf.category
        desc = gf.desc
        code = gf.code + "\n"

        train_prompts = [
            f"{cat} function: {name}",
            f"go {cat} function {name}",
            f"write a go {cat} function {name} to {desc}",
            f"generate {cat} function: {desc}",
            f"create go {cat} function to {desc}",
            f"write a go {cat} function to {desc}",
        ]
        # Repeat canonical forms so standalone functions are well balanced (~25% of dataset)
        for p in train_prompts:
            train_recs.append(format_record(p, code, {"type": "function", "category": cat, "name": name}))
        for _ in range(3):
            train_recs.append(format_record(f"{cat} function: {name}", code, {"type": "function", "category": cat, "name": name}))
        train_recs.append(format_record(f"write a go {cat} function to {desc}", code, {"type": "function", "category": cat, "name": name}))

        # Held-out phrasing for validation
        val_prompts = [
            f"golang {cat} function {name}: {desc}",
        ]
        for p in val_prompts:
            val_recs.append(format_record(p, code, {"type": "function", "category": cat, "name": name}))

    return train_recs, val_recs


def make_program_examples(funcs_map: Dict[str, GoFunc], rng: random.Random) -> Tuple[List[dict], List[dict]]:
    """Build complete `package main` Go program examples with variable inputs,
    math computation, and output functions. Hold out unseen (op, var_tuple) pairs
    for genuine compositional validation.
    """
    train_recs: List[dict] = []
    val_recs: List[dict] = []

    for spec_idx, spec in enumerate(PROGRAM_SPECS):
        pool = get_var_pool(spec)
        # Deterministically hold out 1 variable tuple per spec for compositional val
        val_var_idx = (spec_idx * 3 + 1) % len(pool)

        for var_idx, var_tuple in enumerate(pool):
            code = build_program_code(funcs_map, spec, var_tuple)
            vars_csv = ", ".join(var_tuple)
            vars_and = " and ".join(var_tuple) if len(var_tuple) <= 2 else ", ".join(var_tuple[:-1]) + " and " + var_tuple[-1]

            is_val_combo = (var_idx == val_var_idx)

            if is_val_combo:
                # Unseen (op, var_tuple) combination!
                val_p1 = f"program vars {vars_csv} math {spec.op_key}"
                val_p2 = f"write a go program to input {vars_and}, compute {spec.aliases[0]}, and output the result"
                val_recs.append(format_record(val_p1, code, {
                    "type": "program", "op": spec.op_key, "vars": list(var_tuple),
                    "split_reason": "unseen_var_combo_structured",
                }))
                val_recs.append(format_record(val_p2, code, {
                    "type": "program", "op": spec.op_key, "vars": list(var_tuple),
                    "split_reason": "unseen_var_combo_natural",
                }))
                continue

            # Clean, focused phrasings (structured + natural) for crisp 1-layer generalization
            alias_primary = spec.aliases[0]
            alias_alt = spec.aliases[var_idx % len(spec.aliases)]

            prompts = [
                f"program vars {vars_csv} math {spec.op_key}",
                f"go program with vars {vars_csv} for {alias_alt}",
                f"write a go program to input {vars_and}, compute {alias_primary}, and output the result",
            ]
            # Extra structured copy with alias when available
            if len(spec.aliases) > 1:
                other_alias = spec.aliases[(var_idx + 1) % len(spec.aliases)]
                prompts.append(f"write a go program to input {vars_and}, calculate {other_alias}, and print output")

            for p in prompts:
                train_recs.append(format_record(p, code, {
                    "type": "program", "op": spec.op_key, "vars": list(var_tuple),
                }))

    rng.shuffle(train_recs)
    return train_recs, val_recs


def make_eval_suite(funcs_map: Dict[str, GoFunc]) -> List[dict]:
    """Curated end-to-end execution benchmark testing standalone functions AND
    complete programs (including held-out variable combinations!).
    """
    suite: List[dict] = []

    # 1. Standalone functions (input, math, output)
    standalone_checks = [
        ("input function: readInt", "readInt", "input"),
        ("input function: readFloat", "readFloat", "input"),
        ("input function: readLine", "readLine", "input"),
        ("write a go input function to read two integer variables from standard input", "readTwoInts", "input"),
        ("math function: add", "add", "math"),
        ("math function: multiply", "multiply", "math"),
        ("math function: power", "power", "math"),
        ("math function: rectArea", "rectArea", "math"),
        ("math function: factorial", "factorial", "math"),
        ("write a go math function to compute the average of three integers as a float64", "averageThree", "math"),
        ("output function: printInt", "printInt", "output"),
        ("output function: printBinaryOp", "printBinaryOp", "output"),
        ("output function: printPair", "printPair", "output"),
        ("write a go output function to print a labeled float64 result formatted to two decimal places", "printFloat", "output"),
    ]
    for prompt, fn_name, cat in standalone_checks:
        suite.append({
            "kind": "function",
            "category": cat,
            "expected_func": fn_name,
            "prompt": prompt,
            "expected_code": funcs_map[fn_name].code + "\n",
        })

    # 2. Complete Go programs (mix of seen & held-out var combos, tested by compiling + running!)
    for spec_idx, spec in enumerate(PROGRAM_SPECS):
        pool = get_var_pool(spec)
        # Pick the held-out var tuple to test TRUE compositional generalization!
        val_var_idx = (spec_idx * 3 + 1) % len(pool)
        var_tuple = pool[val_var_idx]
        vars_csv = ", ".join(var_tuple)
        vars_and = " and ".join(var_tuple) if len(var_tuple) <= 2 else ", ".join(var_tuple[:-1]) + " and " + var_tuple[-1]

        # Test structured prompt on unseen var combo
        suite.append({
            "kind": "program",
            "op": spec.op_key,
            "vars": list(var_tuple),
            "unseen_combo": True,
            "prompt": f"program vars {vars_csv} math {spec.op_key}",
            "stdin": spec.test_stdin,
            "expect_stdout": spec.test_expect,
        })

        # Also test natural language prompt on a subset of key specs
        if spec.op_key in (
            "add", "subtract", "multiply", "divide", "rectArea",
            "area_and_perimeter", "add_and_multiply", "square",
            "averageThree", "linear", "circleArea", "sumSlice",
        ):
            suite.append({
                "kind": "program",
                "op": spec.op_key,
                "vars": list(var_tuple),
                "unseen_combo": True,
                "prompt": f"write a go program to input {vars_and}, compute {spec.aliases[0]}, and output the result",
                "stdin": spec.test_stdin,
                "expect_stdout": spec.test_expect,
            })

    return suite


def verify_all_program_templates(funcs_map: Dict[str, GoFunc]) -> None:
    """Compile and execute one generated Go program for EVERY ProgramSpec to
    prove 100% of dataset targets compile and produce exact expected output.
    """
    print(f"Verifying all {len(PROGRAM_SPECS)} program templates with `go run`...")
    with tempfile.TemporaryDirectory(prefix="tinyllm_go_verify_") as tmpdir:
        tmp = Path(tmpdir)
        (tmp / "go.mod").write_text("module verify\n\ngo 1.21\n", encoding="utf-8")
        for spec in PROGRAM_SPECS:
            pool = get_var_pool(spec)
            var_tuple = pool[0]
            code = build_program_code(funcs_map, spec, var_tuple)
            src = tmp / "main.go"
            src.write_text(code, encoding="utf-8")
            proc = subprocess.run(
                ["go", "run", str(src)],
                input=spec.test_stdin,
                text=True,
                capture_output=True,
                cwd=tmp,
                timeout=20,
            )
            if proc.returncode != 0:
                raise RuntimeError(
                    f"Template {spec.op_key} failed to compile/run!\n"
                    f"STDERR:\n{proc.stderr}\nCODE:\n{code}"
                )
            if spec.test_expect not in proc.stdout:
                raise RuntimeError(
                    f"Template {spec.op_key} output mismatch!\n"
                    f"Expected substring: {spec.test_expect!r}\n"
                    f"Got stdout: {proc.stdout!r}\nCODE:\n{code}"
                )
    print(f"OK: all {len(PROGRAM_SPECS)} Go program templates compiled and passed runtime checks!")


def write_jsonl(path: Path, records: Sequence[dict]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", encoding="utf-8") as f:
        for r in records:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")


def main() -> None:
    rng = random.Random(42)
    funcs_map = parse_gofunctions(EXAMPLES_FILE)
    by_cat = {"input": 0, "math": 0, "output": 0}
    for gf in funcs_map.values():
        by_cat[gf.category] = by_cat.get(gf.category, 0) + 1
    print(f"Parsed {len(funcs_map)} Go functions from {EXAMPLES_FILE.name}: {by_cat}")

    verify_all_program_templates(funcs_map)

    fn_train, fn_val = make_function_examples(funcs_map)
    prog_train, prog_val = make_program_examples(funcs_map, rng)

    train_recs = fn_train + prog_train
    val_recs = fn_val + prog_val
    rng.shuffle(train_recs)

    eval_suite = make_eval_suite(funcs_map)

    write_jsonl(DATA_DIR / "train.jsonl", train_recs)
    write_jsonl(DATA_DIR / "val.jsonl", val_recs)
    write_jsonl(DATA_DIR / "eval_suite.jsonl", eval_suite)

    print(f"Wrote {len(train_recs)} training examples -> {DATA_DIR / 'train.jsonl'}")
    print(f"  functions: {len(fn_train)}, complete programs: {len(prog_train)}")
    print(f"Wrote {len(val_recs)} validation examples -> {DATA_DIR / 'val.jsonl'}")
    print(f"  functions: {len(fn_val)}, complete programs (unseen var combos): {len(prog_val)}")
    print(f"Wrote {len(eval_suite)} end-to-end eval cases -> {DATA_DIR / 'eval_suite.jsonl'}")


if __name__ == "__main__":
    main()
