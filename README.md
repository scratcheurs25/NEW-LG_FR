# NEW LG_FR

**NEW LG_FR** is an experimental programming-language project around **LG-SM**, a low-level intermediate language that is compiled into Go.

LG-SM source files use the `.sm` extension. The compiler parses instructions, generates Go source code, and uses a small runtime for memory, types, stacks, and operations.

> LG-SM is an intermediate language for the LG-FR project. It is not currently a drop-in replacement for a general-purpose language and should be considered experimental.

## Features

- Address-based memory model with named memory slots
- Integer, text, boolean, character, null, and list types
- Arithmetic, comparison, and boolean operations
- Conditionals, loops, functions, imports, and stacks
- Direct generation of Go source code
- A runtime written in Go/Cgo for compiled LG-SM programs
- Prebuilt `lg-sm.exe` for Windows

## How it works

```text
.sm source
    |
    v
LG-SM parser
    |
    v
Instruction list
    |
    v
Go code generator
    |
    v
Generated Go program
```

LG-SM programs are translated into Go rather than executed directly by an interpreter.

## Requirements

- **Go 1.25.5 or newer** (see `lg-SM compiler/go.mod`)
- A Cgo-capable environment if building or running Cgo-dependent runtime code
- Windows, for the included `lg-sm.exe` and `compile.bat`; the Go compiler can also be built on other platforms

## Quick start

All compiler commands below assume that the working directory is `lg-SM compiler`.

### Windows

Build the compiler from the project directory:

```bat
cd "lg-SM compiler"
go build -o lg-sm.exe lg-sm.go
```

Compile and run the hello-world example:

```bat
lg-sm.exe --filename LG-SM_program\hello_world.sm --output out\hello_world.go
go run out\hello_world.go
```

You can also use the convenience script:

```bat
compile.bat LG-SM_program\hello_world.sm
```

By default, `compile.bat` generates `out/main.go`, builds it, and runs `main.exe`.

To generate Go source without compiling or running it:

```bat
compile.bat LG-SM_program\hello_world.sm hello_world.go --noGoComp
```

### Build on Linux or macOS

```bash
cd "lg-SM compiler"
go build -o lg-sm lg-sm.go

./lg-sm \
  --filename LG-SM_program/hello_world.sm \
  --output out/hello_world.go

go run out/hello_world.go
```

## Hello world

`LG-SM_program/hello_world.sm`:

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1024
@text 0
TYPE @text TEXT
METTRE @text <hello world>
AFFICHER @text
```

Output:

```text
hello world
```

## Example programs

The [`lg-SM_program`](lg-SM%20compiler/LG-SM_program) directory contains source examples for:

- Hello world
- File input and output
- Functions
- Imports
- Lists
- Loops and conditions
- Go library calls
- Memory and text operations

## Compiler options

Run the compiler with `--help` to see the current command-line interface:

```bash
./lg-sm --help
```

The main options are:

| Option | Description |
|---|---|
| `--filename` | Required LG-SM source file |
| `--output` | Required generated Go source file |
| `--log` | Optional compiler log file |
| `--Libs` | Compile source as a library |
| `--NoRuntime` | Generate code without the LG-SM runtime |
| `--package` | Set the package name of the generated Go source |
| `--TestGenerator` | Test the LG-SM generator implementation |

## Documentation

- [`lg-SM compiler/doc.md`](lg-SM%20compiler/doc.md) - language and compiler documentation
- [`lg-SM compiler/runtime/runtime.Cgo`](lg-SM%20compiler/runtime/runtime.Cgo) - runtime implementation
- [`lg-SM compiler/parser`](lg-SM%20compiler/parser) - source parser
- [`lg-SM compiler/generator`](lg-SM%20compiler/generator) - Go code generator

## Repository layout

```text
lg-SM compiler/
├── lg-sm.go                 # Compiler entry point
├── compile.bat              # Windows compile/run helper
├── lg-sm.exe                # Prebuilt Windows compiler
├── doc.md                   # Language documentation
├── go.mod / go.sum          # Go module definition
├── LG-SM_program/           # LG-SM examples
├── parser/                  # Parser implementation
├── generator/               # Go generator implementation
├── runtime/                 # Runtime source
└── self_hosting/            # Generator written in LG-SM
```

## Contributing

Bug reports and pull requests are welcome. Before submitting a change:

1. Use the existing `.sm` examples to reproduce or demonstrate the behavior.
2. Build the Go compiler and test a representative LG-SM program.
3. Keep new language features documented in `lg-SM compiler/doc.md`.
