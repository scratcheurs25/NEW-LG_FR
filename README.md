# NEW-LG_FR

**NEW-LG_FR** is an experimental programming-language project built around **LG-SM**, an address-oriented intermediate language compiled to Go.

LG-SM source uses the `.sm` extension. The compiler parses instructions, generates Go source, and includes a runtime for memory, types, stacks, arithmetic, control flow, and direct Go calls.

> LG-SM is experimental and is not yet a drop-in replacement for a general-purpose programming language.

## Clone the repository

```bash
git clone https://github.com/scratcheurs25/NEW-LG_FR.git
cd NEW-LG_FR
```

## Project overview

The repository contains two experimental compiler stages:

```text
LG-FR source (.lfr)
        |
        v
LG-FR tokenizer + parser + generator
        |
        v
LG-SM source (.sm)
        |
        v
LG-SM parser + generator
        |
        v
Generated Go program + LG-SM runtime
```

Both compiler stages are written in Go. LG-SM translates instructions into Go function calls and control structures; it does not execute LG-SM with a standalone interpreter. LG-FR is earlier in development and currently provides a tokenizer, parser, and LG-SM generator.

## Features

- Address-based memory with named and automatic memory slots
- Integer, text, boolean, character, null, and byte-list types
- Arithmetic, comparison, and boolean operations
- Conditions and loops
- Functions and direct calls to Go functions
- File input and output
- Normal and argument stacks
- Source-file imports
- Go source generation
- A Go runtime embedded in generated programs
- A Windows executable and batch compile/run helper
- A self-hosted LG-SM generator
- An initial LG-FR frontend that generates LG-SM source

## Build LG-FR

LG-FR has its own Go module:

```bash
cd "lg-FR compiler"
go build -o lg-fr LG-FR.go
```

Compile an LG-FR example:

```bash
./lg-fr \
  --filename first.lfr \
  --output first.sm
```

The result is LG-SM source, ready to pass to the LG-SM compiler.

The `--debug-ast` option prints the parsed syntax tree. The frontend currently accepts the small subset represented by `first.lfr` and `test.sm`.

## Requirements

- Go 1.25.5 or newer, as declared by [`lg-SM compiler/go.mod`](lg-SM%20compiler/go.mod)
- Windows for `lg-sm.exe` and `compile.bat`
- Linux or macOS with a Go toolchain for a native compiler build

Run commands from the repository root unless a command explicitly changes directory.

## Build the compiler

### Windows

```bat
cd "lg-SM compiler"
go build -o lg-sm.exe lg-sm.go
```

### Linux or macOS

```bash
cd "lg-SM compiler"
go build -o lg-sm lg-sm.go
```

## Compile and run a program

The hello-world example is [`lg-SM compiler/LG-SM_program/hello_world.sm`](lg-SM%20compiler/LG-SM_program/hello_world.sm):

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1024
@text 0
TYPE @text TEXT
METTRE @text <hello world>
AFFICHER @text
```

### Windows

```bat
cd "lg-SM compiler"
lg-sm.exe --filename LG-SM_program\hello_world.sm --output out\hello_world.go
go run out\hello_world.go
```

The batch helper provides the shortest workflow:

```bat
compile.bat LG-SM_program\hello_world.sm
```

It generates `out/main.go`, builds `out/main.exe`, and runs the executable from `out`.

To generate Go source without compiling or running it:

```bat
compile.bat LG-SM_program\hello_world.sm hello_world.go --noGoComp
```

### Linux or macOS

```bash
cd "lg-SM compiler"
./lg-sm \
  --filename LG-SM_program/hello_world.sm \
  --output out/hello_world.go
go run out/hello_world.go
```

The generated program prints:

```text
hello world
```

## Compiler options

```bash
./lg-sm --help
```

| Option | Description |
|---|---|
| `--filename` | LG-SM source file to compile |
| `--output` | Generated Go source file |
| `--log` | Optional compilation log file |
| `--Libs` | Compile source as a library |
| `--NoRuntime` | Generate code without embedding the LG-SM runtime |
| `--package` | Package name for the generated Go source |

## Examples

The [`lg-SM compiler/LG-SM_program`](lg-SM%20compiler/LG-SM_program) directory includes examples for:

| Example | Demonstrates |
|---|---|
| [`hello_world.sm`](lg-SM%20compiler/LG-SM_program/hello_world.sm) | Memory, text values, and output |
| [`test.sm`](lg-SM%20compiler/LG-SM_program/test.sm) | General instruction usage |
| [`test_fonc.sm`](lg-SM%20compiler/LG-SM_program/test_fonc.sm) | Functions |
| [`library_import_test.sm`](lg-SM%20compiler/LG-SM_program/library_import_test.sm) | Library imports |
| [`test_file.sm`](lg-SM%20compiler/LG-SM_program/test_file.sm) | File input and output |
| [`test_list.sm`](lg-SM%20compiler/LG-SM_program/test_list.sm) | Lists |
| [`test_go_libs.sm`](lg-SM%20compiler/LG-SM_program/test_go_libs.sm) | Calls into Go code |
| [`Print.sm`](lg-SM%20compiler/LG-SM_program/Print.sm) | Reusable print functions |

The initial LG-FR examples are in [`lg-FR compiler`](lg-FR%20compiler):

- [`first.lfr`](lg-FR%20compiler/first.lfr) defines a variable and assigns it a value.
- [`test.sm`](lg-FR%20compiler/test.sm) is the generated LG-SM output.

## Language documentation

Read [`lg-SM compiler/doc.md`](lg-SM%20compiler/doc.md) for the parser architecture, memory model, instructions, runtime behavior, and implementation roadmap.

## Repository layout

```text
lg-FR compiler/
├── LG-FR.go                 # LG-FR compiler entry point
├── first.lfr                # First LG-FR example
├── test.sm                  # Generated LG-SM example
├── go.mod / go.sum          # LG-FR Go module
├── tokenizer/               # LG-FR tokenizer
├── parser/                  # LG-FR parser and AST
├── generator/               # LG-FR to LG-SM generator
└── objectif.txt             # Initial language design notes

lg-SM compiler/
├── lg-sm.go                 # Compiler entry point
├── compile.bat              # Windows compile/run helper
├── self_compile.bat         # Rebuild the Go compiler from LG-SM
├── lg-sm.exe                # Prebuilt Windows compiler
├── doc.md                   # Language documentation
├── go.mod / go.sum          # Go module definition
├── LG-SM_program/           # LG-SM example programs
├── parser/                  # LG-SM parser
├── generator/               # Go source generator
├── runtime/                 # Embedded Go runtime
├── self_hosting/            # LG-SM implementation of the generator
└── out/                     # Generated source and build artifacts
```

## Self-hosting

The `generator/generator.go` implementation can be regenerated from the LG-SM generator source:

### Windows

```bat
cd "lg-SM compiler"
self_compile.bat
```

The script runs `lg-sm.exe` on `self_hosting/generator.sm`, writes `generator/generator.go`, and rebuilds `lg-sm.exe`.

LG-SM self-hosting remains under active development.

## Contributing

Bug reports and pull requests are welcome. Before submitting a change:

1. Reproduce it with a small `.sm` example.
2. Build the Go compiler and test the affected instructions.
3. Update [`lg-SM compiler/doc.md`](lg-SM%20compiler/doc.md) for language or compiler changes.
