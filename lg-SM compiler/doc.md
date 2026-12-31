# LG-SM
### Low-level intermediate language and Go compiler

**LG-SM** is a low-level programming language designed to act as an intermediate language between **LG-FR** and **Go (Golang)**.

LG-SM is compiled into Go source code. The generated Go program uses the LG-SM runtime to execute instructions, manage memory, handle types, and perform operations.

The language is based on an address-oriented memory model: variables are represented by addresses pointing to slots in a shared memory tape.

---

# 1. Architecture

LG-SM is composed of three main components:

| Component | Responsibility |
|---|---|
| Parser | Expands direct imports, then converts LG-SM source code into instructions. |
| Generator | Converts parsed instructions into Go code. |
| Runtime | Provides memory management, operations, stacks, and execution helpers. |

### Compilation pipeline

```text
       LG-FR
          |
          v
      LG-SM code
          |
          v
        Parser
          |
          v
   Instruction array
          |
          v
      Generator
          |
          v
      Go source
          |
          v
   LG-SM Runtime
          |
          v
      Execution
```

LG-SM is therefore not interpreted directly. Its instructions are translated into Go function calls and Go control structures.

---

# 2. Program structure

`EXECUTION` marks the start of the main program. Imports and function declarations can appear before it.

```lg-sm
EXECUTION

// Program instructions start here.
```

The compiler generates the Go `main()` function when it encounters `EXECUTION`.

## 2.1 Comments

Comments start with `//`.

```lg-sm
EXECUTION

// This is a comment
```

## 2.2 Imports (`IMPORT`)

`IMPORT path` inserts the contents of `path.sm` at that line before parsing. Place imports that define functions before `EXECUTION`.

For example, [Print.sm](LG-SM_program/Print.sm) defines `AFFICHER_ENTIER`. The function takes an integer from the argument stack and prints it. Save the following program as `LG-SM_program/main.sm` and run the compiler from the directory containing `lg-sm.exe`.

```lg-sm
IMPORT LG-SM_program/Print

EXECUTION
TAILLE_MEMOIRE 2
@nombre 0
ALLOUER @nombre
TYPE @nombre ENTIER
METTRE @nombre 10
EMPILER_ARGUMENT @nombre
EXECUTER AFFICHER_ENTIER
```

```powershell
.\lg-sm.exe --filename LG-SM_program/main.sm --output imports.go
go run .\out\imports.go
```

The program prints `10`. Even though both source files are in the same folder, the path starts with `LG-SM_program/` because relative paths use the compiler's working directory.

- Start `IMPORT` in the first column and follow it with one space. Omit quotes and the `.sm` extension. The compiler adds the extension automatically.
- The entire rest of the line is the path, including any spaces. Put comments on separate lines and avoid trailing spaces. Compilation stops if the file cannot be read.
- Only imports in the main source file are expanded. Import each dependency there once. Repeating an import inserts the same code again and can duplicate function definitions.

## 2.3 Stopping on an error with `QUITTER`

`QUITTER @message` stops the entire program, including when called inside a loop or function. Supply a `TEXT` slot or an immediate such as `QUITTER #<Invalid index>`. A numeric operand such as `QUITTER 0` refers to memory address 0.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@message 0
TYPE @message TEXT
METTRE @message <Crochet fermant manquant>
QUITTER @message
```

The Go runtime writes `panic: Crochet fermant manquant` and a stack trace to standard error. The compiled executable exits with a nonzero status (2 in the Windows tests). Passing any other slot type triggers `panic: QUITTER doit avoir un TEXT`. To exit only the current loop, use `SAUT`.

---

# 3. Memory management

LG-SM uses a memory tape to store variables.

Each variable is associated with an address.

The runtime represents a memory slot using:

```go
type RT_MemCase struct {
    storageType int8
    value       []byte
}
```

The memory tape is represented by:

```go
var RT_MEMORY_TAPE []RT_MemCase
```

Each slot contains:
- `storageType`: the type of the stored value.
- `value`: the binary representation of the value.

## 3.1 Memory size

Use `TAILLE_MEMOIRE` to define the size of the memory tape.

```lg-sm
EXECUTION

TAILLE_MEMOIRE 1024
```

This creates a memory tape containing 1024 slots.

## 3.2 Declaring addresses

Use `@name` for a global address name and `/name` for a name local to the current call. Both can appear wherever an instruction expects an address.

```lg-sm
EXECUTION

@variable 0
@anotherVariable 1
```

This creates two constants associating names with memory addresses.

Internally, the runtime stores these associations in:

```go
RT_CONST_VAR
```

For example:

```lg-sm
@variable 0
```

Corresponds to:

```go
RT_CONST_VAR["variable"] = 0
```

An address can be referenced by either its numerical value or its declared name.

```lg-sm
TYPE @variable ENTIER
TYPE 0 ENTIER
```

Both instructions reference address 0.

In an input position, `#0` passes the integer zero directly. See [Immediate values](#immediate-values).

### Local variables

`/message 0` gives slot 0 a local name. `/message PRO_ADDRESSE_LIBRE` selects the first free slot. Declare each name before using it. Each function call starts with an empty set of local names, including recursive calls. `RETOUR` restores the caller's names. Loops and conditions keep the current scope.

`/message` and `@message` are independent names. If both refer to slot 0, writing through either name changes the same data. Naming a slot leaves its allocation unchanged.

Inside a function, `LOCAL /message` reserves the slot until `RETOUR` clears its contents, resets its type to `NULL` and frees it. With `LOCAL @message` the name remains global. With `ALLOUER`, release the slot yourself with `LIBERATION`, even when its name starts with `/`.

```lg-sm
FONCTION saluer
    /message PRO_ADDRESSE_LIBRE
    LOCAL /message
    TYPE /message TEXT
    METTRE /message <fonction>
    AFFICHER /message
RETOUR

EXECUTION
TAILLE_MEMOIRE 2
/message PRO_ADDRESSE_LIBRE
ALLOUER /message
TYPE /message TEXT
METTRE /message <principal>
EXECUTER saluer
AFFICHER /message
LIBERATION /message
```

The program prints `fonction` and then `principal`. The main program reserves slot 0, so `saluer` uses slot 1. After `RETOUR`, `/message` refers to slot 0 again.

## 3.3 Automatic address allocation

LG-SM provides `PRO_ADDRESSE_LIBRE` to retrieve a free memory address.

```lg-sm
EXECUTION

TAILLE_MEMOIRE 1024

@variable PRO_ADDRESSE_LIBRE
```

This stores the result of `RT_PRO_ADDRESSE_LIBRE()` as a constant.

## 3.4 Allocating and freeing memory

The following instructions manage slot allocation.

| Instruction | Description |
|---|---|
| `ALLOUER` | Marks an address as occupied. |
| `LOCAL` | Reserves the slot for the current function call. `RETOUR` frees and resets it. |
| `LIBERER` | Marks an address as available and keeps its type and value. |
| `LIBERATION` | Frees the slot, sets its type to `NULL` and clears its value. |

Example:

```lg-sm
EXECUTION

TAILLE_MEMOIRE 1024

@variable PRO_ADDRESSE_LIBRE
ALLOUER @variable

// Use the allocated memory here.

LIBERER @variable
```

**Important:** The allocation system currently tracks occupancy separately from the memory tape. `ALLOUER` and `LIBERER` do not automatically initialize or erase the stored value.

## 3.5 Clearing a memory slot with `EFFACER`

`EFFACER @address` replaces the stored value with an empty sequence of bytes. It preserves the slot's type, name and allocation status. It works with any slot type. To set an integer to zero, use `METTRE @address 0`.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@message 0
ALLOUER @message
TYPE @message TEXT
METTRE @message <Bonjour>
EFFACER @message
AFFICHER @message
LIBERER @message
```

`AFFICHER` prints a blank line. The slot stays allocated until `LIBERER`. If the slot contains a file path, `EFFACER` clears the path in memory and leaves the file on disk untouched.

## 3.6 Freeing and resetting a slot with `LIBERATION`

`LIBERATION @address` takes one named or numeric address. It frees the slot, sets its type to `NULL` and clears its stored bytes. Use `LIBERER` alone to keep the type and value.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@message 0
ALLOUER @message
TYPE @message TEXT
METTRE @message <Bonjour>
LIBERATION @message
```

The last line is equivalent to the following three instructions.

```lg-sm
LIBERER @message
TYPE @message NULL
EFFACER @message
```

The name `@message` still refers to address `0`. The next call to `PRO_ADDRESSE_LIBRE` can reuse this slot.

---

# 4. Type system

LG-SM uses explicit type declarations.

The `TYPE` instruction associates a memory address with a type.

## 4.1 Supported types

| LG-SM type | Go equivalent | Runtime constant |
|---|---|---|
| `NULL` | Unset slot type | `TYPE_NULL` (0) |
| `ENTIER` | `int64` | `TYPE_ENTIER` (1) |
| `CARATERE` | `byte` | `TYPE_CHARATER` (2) |
| `BOOLEEN` | `bool` | `TYPE_BOOLEEN` (3) |
| `TEXT` | `string` | `TYPE_TEXT` (4) |
| `LISTE` | `[]byte` | `TYPE_LIST` (5) |

The actual runtime representation of these values is `[]byte`.

## 4.2 Declaring a type

Syntax:

```lg-sm
TYPE address type
```

Example:

```lg-sm
EXECUTION

@number 0
TYPE @number ENTIER
```

### Resetting a slot's type with `NULL`

Every new memory slot starts with type `NULL`. Use `TYPE @message NULL` to remove its current type. The stored bytes, address name and allocation status stay unchanged.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@message 0
TYPE @message TEXT
METTRE @message <Bonjour>
TYPE @message NULL
TYPE @message TEXT
AFFICHER @message
```

The program prints `Bonjour` because restoring `TEXT` makes the original bytes available as text again. To clear the bytes, use `EFFACER @message`. To make the slot available for allocation, use `LIBERER @message`.

`NULL` is a type marker. It cannot be assigned as a literal with `METTRE`. Use `METTRE @message <NULL>` to store the four letters as text.

### Reading a type with `OBTENIR_TYPE`

`OBTENIR_TYPE @source @destination` writes the numeric type code from section 4.1 into the destination. Declare the destination as `ENTIER` first. The instruction replaces its bytes and preserves its declared type. Use a separate destination to keep the source value intact.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@source 0
@destination 1
TYPE @source TEXT
TYPE @destination ENTIER
OBTENIR_TYPE @source @destination
CONVERTIRE @destination TEXT
AFFICHER @destination
```

This prints `4` because the source has type `TEXT`, even though it contains no text yet. A newly initialized slot with type `NULL` returns `0`.

## 4.3 Assigning values

Use `METTRE` to assign a value to a memory address.

Syntax:

```lg-sm
METTRE address value
```

Supported literal formats:

| Type | Syntax | Example |
|---|---|---|
| Integer | Number | `42` |
| Text | Between `< >` | `<Hello world>` |
| Character | Between `' '` | `'A'` |
| Boolean | `vrais` or `faux` | `vrais` |

Example:

```lg-sm
EXECUTION

@number 0
@text 1
@character 2
@boolean 3

TYPE @number ENTIER
TYPE @text TEXT
TYPE @character CARATERE
TYPE @boolean BOOLEEN

METTRE @number 42
METTRE @text <Hello world>
METTRE @character 'A'
METTRE @boolean vrais
```

### Immediate values

Prefix a literal with `#` to use it directly as a read-only input. No space goes after `#`. You can mix addresses and immediate values in the same instruction.

| Input | Meaning |
|---|---|
| `10` | Read memory slot 10. |
| `@count` | Read the slot named `@count`. |
| `#10`, `#-42` | Pass a signed 64-bit `ENTIER`. |
| `#<hello world>`, `#<>` | Pass a `TEXT` value, including spaces or an empty string. `\n` inserts a newline. |
| `#'A'` | Pass a single byte of type `CARATERE`. |
| `#vrais`, `#faux` | Pass a `BOOLEEN`. |

This program uses one memory slot and prints `30`, `hello world` and `A` on separate lines.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@total 0
TYPE @total ENTIER
AJOUTER #10 #20 @total
CONVERTIRE @total TEXT
AFFICHER @total
SI #vrais
    AFFICHER #<hello world>
FIN
EMPILER #'A'
DEPILER @total
CONVERTIRE @total TEXT
AFFICHER @total
```

Only the following input positions accept `#`. Count arguments from 1, starting after the instruction name.

| Instructions | Positions |
|---|---|
| `AJOUTER`, `SOUSTRAIRE`, `MULTIPLIER`, `DIVISER_ENTIER`, `CONDITION_EGAL`, `CONDITION_INFERIEURE`, `CONDITION_SUPERIEURE`, `BOOLEEN_ET`, `BOOLEEN_OU` | 1 and 2 |
| `FUSIONER`, `CARATERE`, `ECRIRE` | 1 and 2 |
| `PORTION` | 1, 2 and 3 |
| `METTRE_LISTE` | 2 and 3 |
| `RECUPERER_LISTE` | 2 |
| `SI`, `SINON`, `POUR`, `CAS`, `BOOLEEN_NON`, `AFFICHER`, `IMPRIMER`, `QUITTER`, `LONGUEUR`, `LIRE`, `COPIER`, `OBTENIR_TYPE`, `EMPILER`, `EMPILER_ARGUMENT` | 1 |

Use the input type required by the instruction. For example, `PORTION #<hello world> #6 #11 @result` writes `world` to a `TEXT` slot. `AJOUTER @count #1 @count` increments an existing integer. `OBTENIR_TYPE #vrais @type` writes `3` to an integer slot.

**Write targets require addresses.** `AJOUTER #1 #2 #3` fails because the result needs a writable slot. `TYPE`, `CONVERTIRE` and `DEPILER` also need writable addresses. Keep the existing literal syntax in `METTRE @count 10` and `TAILLE_MEMOIRE 64`. Address declarations such as `@count 0` take an address or `PRO_ADDRESSE_LIBRE`. There are no immediate forms for `NULL` or `LISTE`.

**Parser limits.** Studio flags malformed immediates such as `#` and `#xyz` that the compiler can silently turn into zero. Use `#< >` for a space in text. To compare a space or a less-than sign as a byte, extract it first, for example `CARATERE #0 #< > @space` or `CARATERE #0 #<<> @less`. The parser splits `#' '` at the space and can absorb later arguments after `#'<'`.

## 4.4 Type conversion

The `CONVERTIRE` instruction changes the type of a memory address.

Conversions to or from `NULL` are unsupported. Use `TYPE` to reset the type or assign a type to an untyped slot.

Syntax:

```lg-sm
CONVERTIRE address type
```

Example:

```lg-sm
EXECUTION

@number 0
TYPE @number ENTIER

METTRE @number 42

CONVERTIRE @number TEXT
```

The runtime supports these conversions:

| Original type | Target type | Supported |
|---|---|---|
| ENTIER | TEXT | Yes |
| ENTIER | BOOLEEN | Yes |
| ENTIER | ENTIER | Yes |
| BOOLEEN | ENTIER | Yes |
| BOOLEEN | TEXT | Yes |
| TEXT | CARATERE | Yes |
| CARATERE | TEXT | Yes |

Unsupported conversions are not currently implemented.

## 4.5 Lists (`LISTE`)

A `LISTE` stores one byte per element. Indexes start at `0`. A new memory slot declared with `TYPE @numbers LISTE` starts empty.

Both list instructions take a list address and an `ENTIER` index. The index can be an immediate. For example, `METTRE_LISTE @numbers #2 #3` writes the byte 3 and `RECUPERER_LISTE @numbers #2 @result` reads it back.

- `METTRE_LISTE @numbers @index @value` writes the first byte of `@value` at the index stored in `@index`. If the index is beyond the end, the list grows and fills any gaps with zeros. Use integers from `0` to `255` to store their exact values.
- `RECUPERER_LISTE @numbers @index @result` reads one byte into `@result` and keeps its declared type. Declare `@result` as `ENTIER` to use the byte as a number.

The following program writes `3` at index `2`, so the list contains `[0, 0, 3]`. It then reads the third element and prints `3`.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 4

@numbers 0
TYPE @numbers LISTE

@index 1
TYPE @index ENTIER
METTRE @index 2

@value 2
TYPE @value ENTIER
METTRE @value 3

METTRE_LISTE @numbers @index @value

@result 3
TYPE @result ENTIER
RECUPERER_LISTE @numbers @index @result
CONVERTIRE @result TEXT
AFFICHER @result
```

**Index limits.** Use nonnegative indices. Both reads and writes grow the list with zero bytes if the index exceeds its current length.

---

# 5. Input and output

## 5.1 Displaying values

LG-SM provides two instructions to display values in the terminal.

| Instruction | Go equivalent | Description |
|---|---|---|
| `AFFICHER` | `fmt.Println()` | Displays a value followed by a newline. |
| `IMPRIMER` | `fmt.Print()` | Displays a value without automatically adding a newline. |

Example:

```lg-sm
EXECUTION

@text 0
TYPE @text TEXT

METTRE @text <Hello world>

AFFICHER @text
IMPRIMER @text
```

Generated runtime calls:

```go
RT_Afficher(RT_GET_CONST("text"))
RT_IMPRIMER(RT_GET_CONST("text"))
```

For literal text, use `AFFICHER #<Hello world>` or `IMPRIMER #<Hello world>`. These instructions print the stored bytes. Convert numbers to `TEXT` in a slot to print their decimal representation.

## 5.2 Reading a full line with `ENTRER`

`ENTRER @destination` reads a full line from standard input, including spaces. The instruction takes exactly one address, such as `@nom` or `0`. Type the text in the terminal when the program runs.

Set the destination type to `TEXT` before reading. For any other type, the runtime returns without reading input or changing the slot.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@nom 0
TYPE @nom TEXT
ENTRER @nom
AFFICHER @nom
```

Type `Alice Martin` and press **Enter**. The program prints `Alice Martin`. No quotes or angle brackets are needed.

The runtime removes the line ending (`LF` or `CRLF`) and preserves leading, repeated and trailing spaces. Pressing **Enter** on an empty line stores an empty string. Each call reads the next line. If the input ends without a final newline, the last line is still stored.

## 5.3 Reading a file with `LIRE`

`LIRE @path @destination` reads an entire file at runtime. The path can be a `TEXT` slot or an immediate such as `#<test.txt>`. The destination must be a `TEXT` slot. Reading replaces its previous value and preserves spaces and line endings. An empty file produces empty text.

Relative paths start in the running program's working directory. When using `compile.bat`, place `test.txt` in `out` because the script runs the program there.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@chemin 0
@contenu 1
TYPE @chemin TEXT
TYPE @contenu TEXT
METTRE @chemin <test.txt>
LIRE @chemin @contenu
IMPRIMER @contenu
EFFACER @contenu
```

`IMPRIMER` displays the contents without adding a newline. Clearing `@contenu` leaves `test.txt` unchanged. The program stops with a runtime error if either slot has the wrong type or the file cannot be read.

For example, [test_file.sm](LG-SM_program/test_file.sm) reads `test.txt`, displays its contents and uses `PORTION` to extract bytes 19 through 29. The file must contain at least 30 bytes.

## 5.4 Writing a file with `ECRIRE`

`ECRIRE @chemin @contenu` writes the second input to the path in the first input. Both accept `TEXT` slots or immediates, as in `ECRIRE #<message.txt> #<Bonjour LG-SM>`. The instruction creates the file if it is missing. **If the file already exists, the entire previous contents are overwritten.** Writing empty text leaves a zero-byte file.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@chemin 0
@contenu 1
TYPE @chemin TEXT
TYPE @contenu TEXT
METTRE @chemin <message.txt>
METTRE @contenu <Bonjour LG-SM>
ECRIRE @chemin @contenu
```

The file contains exactly `Bonjour LG-SM`, with no added newline. Relative paths start in the running program's working directory. With `compile.bat`, the example writes to `out/message.txt`. The parent directory must already exist. A wrong slot type or a failed write stops the program with a runtime error.

To append text, read the file with `LIRE @a @text`, use `FUSIONER @text @b @text` to append the text in `@b`, then write the combined text back with `ECRIRE @a @text`.

---

# 6. Mathematical operations

LG-SM provides instructions for arithmetic operations.

Arithmetic instructions read two integer inputs and write to a destination address. Each input can be an address or an immediate.

```text
INSTRUCTION inputA inputB addressResult
```

The result is stored in the third address.

## 6.1 Arithmetic instructions

| Instruction | Operation | Equivalent |
|---|---|---|
| `AJOUTER` | Addition | `A + B` |
| `SOUSTRAIRE` | Subtraction | `A - B` |
| `MULTIPLIER` | Multiplication | `A * B` |
| `DIVISER_ENTIER` | Integer division | `A / B` |

Example:

```lg-sm
EXECUTION

@a 0
@b 1
@result 2

TYPE @a ENTIER
TYPE @b ENTIER
TYPE @result ENTIER

METTRE @a 10
METTRE @b 5

AJOUTER @a @b @result
AFFICHER @result
```

Output:

```text
15
```

## 6.2 Comparison operations

Comparison instructions return a Boolean value in the result address.

| Instruction | Operation |
|---|---|
| `CONDITION_EGAL` | A == B |
| `CONDITION_SUPERIEURE` | A > B |
| `CONDITION_INFERIEURE` | A < B |

Syntax:

```lg-sm
CONDITION_EGAL @a @b @result
```

Example:

```lg-sm
EXECUTION

@a 0
@b 1
@result 2

TYPE @a ENTIER
TYPE @b ENTIER
TYPE @result BOOLEEN

METTRE @a 10
METTRE @b 10

CONDITION_EGAL @a @b @result
```

## 6.3 Boolean operations

| Instruction | Operation |
|---|---|
| `BOOLEEN_ET` | A AND B |
| `BOOLEEN_OU` | A OR B |
| `BOOLEEN_NON` | NOT A |

Examples:

```lg-sm
BOOLEEN_ET @a @b @result
BOOLEEN_OU @a @b @result
BOOLEEN_NON @a @result
```

---

# 7. Conditions

Start a conditional block with `SI` or `SINON`. Optionally add a second branch with `AUTREMENT`. Each block ends with its own `FIN`.

## 7.1 SI

`SI` executes a block if its Boolean input is true. It accepts a slot or an immediate such as `#vrais`.

Syntax:

```lg-sm
SI @condition

// Instructions

FIN
```

Example:

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2

@condition 0
@text 1

TYPE @condition BOOLEEN
TYPE @text TEXT

METTRE @condition vrais

SI @condition
    METTRE @text <The condition is true>
    AFFICHER @text
FIN
```

## 7.2 SINON

`SINON` executes a block if its Boolean input is false. It accepts a slot or an immediate such as `#faux`.

Syntax:

```lg-sm
SINON @condition

// Instructions

FIN
```

Example:

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2

@condition 0
@text 1

TYPE @condition BOOLEEN
TYPE @text TEXT

METTRE @condition faux

SINON @condition
    METTRE @text <The condition is false>
    AFFICHER @text
FIN
```

`SINON @condition` starts an independent test and reads the current value of the condition.

## 7.3 AUTREMENT

`AUTREMENT` takes no arguments. Place it once at most, before the `FIN` of the innermost open `SI` or `SINON`. The two branches share a single `FIN`. The program selects one branch when it evaluates the condition.

| Opening instruction | First branch | `AUTREMENT` branch |
|---|---|---|
| `SI @condition` | `vrais` | `faux` |
| `SINON @condition` | `faux` | `vrais` |

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@condition 0
@message 1
TYPE @condition BOOLEEN
TYPE @message TEXT
METTRE @condition vrais

SI @condition
    METTRE @condition faux
    METTRE @message <Oui>
AUTREMENT
    METTRE @message <Non>
FIN
AFFICHER @message
```

This prints `Oui`. Changing the condition inside the first branch does not trigger a second test. Set the initial value to `faux` to print `Non`. In nested conditions, close the inner block with `FIN` before writing the outer `AUTREMENT`.

## 7.4 POUR, CAS and DEFAUT

`POUR` evaluates its operand once. The first matching `CAS` runs, then execution continues after the matching `FIN`. There is no fallthrough. If no case matches, the optional `DEFAUT` branch runs. Without it, execution skips the block.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@choice 0
@alternate 1
TYPE @choice ENTIER
TYPE @alternate ENTIER
METTRE @choice 2
METTRE @alternate 2

POUR @choice
CAS #1
    AFFICHER #<One>
CAS @alternate
    AFFICHER #<Two>
DEFAUT
    AFFICHER #<Other>
FIN
```

This prints `Two`. Change `METTRE @choice 2` to `METTRE @choice 1` for `One` or to `METTRE @choice 3` for `Other`.

- `POUR` and `CAS` each take one address or [immediate value](#immediate-values). For example, `CAS 1` reads slot 1 and `CAS #1` uses the integer 1.
- The runtime compares both the type and the stored bytes. The character `#'A'` and the text `#<A>` select different branches.
- Place instructions under a `CAS` or `DEFAUT` label. Use at most one `DEFAUT` per `POUR`, with no argument. A block may contain only `DEFAUT`.
- All branches share one `FIN`. A nested `POUR`, `SI`, `SINON` or `REPETER` needs its own `FIN`. Use `AUTREMENT` only with `SI` or `SINON`.

**Current limitations.** Initialize integer slots explicitly with `METTRE` before testing them. A fresh integer slot can miss `CAS #0` even when `CONDITION_EGAL` reports equality ([#27](https://github.com/scratcheurs25/NEW-LG_FR/issues/27)). When a `POUR` sits inside a loop, `SAUT` in a case exits the selection and the loop continues ([#26](https://github.com/scratcheurs25/NEW-LG_FR/issues/26)). Some malformed blocks only fail during Go compilation, and extra arguments may be ignored ([#28](https://github.com/scratcheurs25/NEW-LG_FR/issues/28)).

---

# 8. Loops

`REPETER` starts a loop. When execution reaches its matching `FIN`, the next iteration begins. Each `FIN` closes the innermost open `SI`, `SINON`, `POUR` or `REPETER` block.

Syntax:

```lg-sm
REPETER
    // Instructions
FIN
```

Example:

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
REPETER
    AFFICHER #<Hello>
FIN
```

## 8.1 Breaking a loop

`SAUT` exits the innermost `REPETER` or `POUR` in the current compiler. To leave a loop from a nested selection, set a flag in the selected branch and test it after the selection's `FIN`.

Example:

```lg-sm
EXECUTION
TAILLE_MEMOIRE 3
@i 0
@done 1
@line 2
TYPE @i ENTIER
TYPE @done BOOLEEN
METTRE @i 0

REPETER
    CONDITION_SUPERIEURE @i #10 @done
    SI @done
        SAUT
    FIN
    TYPE @line ENTIER
    COPIER @i @line
    CONVERTIRE @line TEXT
    AFFICHER @line
    AJOUTER @i #1 @i
FIN
```

This example prints 0 through 10, one number per line. The first `FIN` closes `SI @done`. The second closes `REPETER`. Converting a copy to `TEXT` keeps the counter available for arithmetic.

---

# 9. Functions

Functions allow reusable code blocks to be defined and executed.

## 9.1 Function declaration

Syntax:

```lg-sm
FONCTION function_name

// Function instructions

RETOUR
```

Example:

```lg-sm
FONCTION hello

@text 0
TYPE @text TEXT

METTRE @text <Hello from a function!>
AFFICHER @text

RETOUR
```

The Go generator translates the function into a Go function named `CSM_hello`.

## 9.2 Executing a function

Use `EXECUTER` to call a function.

```lg-sm
EXECUTION

EXECUTER hello
```

The generated Go code calls:

```go
CSM_hello()
```

## 9.3 Function arguments

LG-SM provides a dedicated argument stack for function arguments.

The argument stack uses:

| Instruction | Description |
|---|---|
| `EMPILER_ARGUMENT` | Pushes a memory slot onto the argument stack. |
| `DEPILER_ARGUMENT` | Retrieves the last argument from the argument stack. |

Example:

```lg-sm
EXECUTION

@number 0

TYPE @number ENTIER
METTRE @number 42

EMPILER_ARGUMENT @number

EXECUTER my_function

FONCTION my_function

@result 1
TYPE @result ENTIER

DEPILER_ARGUMENT @result

AFFICHER @result

RETOUR
```

This example passes the value through the argument stack.

## 9.4 Calling Go functions with `GOFUNC`

`GOFUNC name` emits the Go call `name()`. Write the exact, case-sensitive function name without parentheses or arguments. Use `EXECUTER name` for LG-SM functions, which compile to `CSM_name()`.

The Go function must be available in the generated program's `package main` and callable without arguments. To provide a new implementation, add a function such as `func MY_ACTION() { ... }` to `out/libs.go`. A Go return value is discarded. The function can exchange data with LG-SM through the runtime.

For example, `INCREMENT` in [out/libs.go](out/libs.go) pops one integer from the argument stack and pushes its successor. The following program retrieves the result and prints `5`.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 1
@n 0
TYPE @n ENTIER
METTRE @n 4
EMPILER_ARGUMENT @n
GOFUNC INCREMENT
DEPILER_ARGUMENT @n
CONVERTIRE @n TEXT
AFFICHER @n
```

Save this program as `increment.sm` in the compiler directory. Include the Go library when running the generated code.

```powershell
.\lg-sm.exe --filename increment.sm --output increment.go
go run .\out\increment.go .\out\libs.go
```

Alternatively, [test_go_libs.sm](LG-SM_program/test_go_libs.sm) leaves the result on the argument stack for `EXECUTER AFFICHER_ENTIER`. Run `.\compile.bat LG-SM_program/test_go_libs.sm --Libs` to print `0` and then `1`. The batch script's `--Libs` option includes `libs.go` in the Go build. Passing `--Libs` directly to `lg-sm.exe` instead generates LG-SM library code.

The VS Code extension detects functions in `out/libs.go` and `runtime/runtime.go`. Type `GOFUNC` followed by a space for suggestions. Hover over the function name for its signature and source location, or press **F12** to open its definition.

---

# 10. Stack management

LG-SM has two independent stacks.

## 10.1 Normal stack

The normal stack stores complete memory slots (`RT_MemCase`).

| Instruction | Description |
|---|---|
| `EMPILER` | Pushes a memory slot onto the stack. |
| `DEPILER` | Retrieves the last memory slot. |

Example:

```lg-sm
EXECUTION

@number 0

TYPE @number ENTIER
METTRE @number 42

EMPILER @number

METTRE @number 100

DEPILER @number

AFFICHER @number
```

Output:

```text
42
```

## 10.2 Argument stack

The argument stack works similarly but is independent of the normal stack.

```lg-sm
EMPILER_ARGUMENT @number
DEPILER_ARGUMENT @number
```

---

# 11. Text operations

## 11.1 Character extraction

The `CARATERE` instruction extracts a character from a text using its index.

Syntax:

```lg-sm
CARATERE index text resultAddress
```

The index is zero-based.

Example:

```lg-sm
EXECUTION

@text 0
@index 1
@result 2

TYPE @text TEXT
TYPE @index ENTIER
TYPE @result CARATERE

METTRE @text <hello world>
METTRE @index 1

CARATERE @index @text @result

AFFICHER @result
```

Output:

```text
e
```

The runtime uses the index to retrieve a byte from the text.

## 11.2 Joining text with `FUSIONER`

`FUSIONER @debut @fin @destination` concatenates two `TEXT` inputs without a separator. Either input can be immediate. The destination must be a `TEXT` slot.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 3
@debut 0
@fin 1
@message 2
TYPE @debut TEXT
TYPE @fin TEXT
TYPE @message TEXT
METTRE @debut <Bonjour, >
METTRE @fin <Alice>
FUSIONER @debut @fin @message
AFFICHER @message
```

The program prints `Bonjour, Alice`. The space after the comma comes from the first text. The destination can be either source. For example, `FUSIONER @debut @fin @debut` appends the second text to the first in place.

## 11.3 Counting bytes with `LONGUEUR`

`LONGUEUR @texte @taille` counts the bytes in a `TEXT` input and stores the count in the `ENTIER` slot `@taille`. For example, `LONGUEUR #<café> @taille` stores `5`. An empty text has length `0`. The runtime stops with an error if either argument has the wrong type.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 2
@texte 0
@taille 1
TYPE @texte TEXT
TYPE @taille ENTIER
METTRE @texte <café>
LONGUEUR @texte @taille
CONVERTIRE @taille TEXT
AFFICHER @taille
```

The program prints `5`. In UTF-8, `c`, `a` and `f` take one byte each and `é` takes two. When using `CARATERE`, start at index `0` and stop before the index reaches the byte count.

## 11.4 Extracting part of a text with `PORTION`

`PORTION @texte @debut @fin @resultat` stores a range of bytes in a `TEXT` destination slot. The `TEXT` input and both `ENTIER` indices can each be an address or an immediate.

Byte indices start at zero. **The start is included and the end is excluded.** The result contains exactly `fin - debut` bytes. Equal indices give an empty text.

```lg-sm
EXECUTION
TAILLE_MEMOIRE 4
@texte 0
@debut 1
@fin 2
@resultat 3
TYPE @texte TEXT
TYPE @debut ENTIER
TYPE @fin ENTIER
TYPE @resultat TEXT
METTRE @texte <Un café chaud>
METTRE @debut 3
METTRE @fin 8
PORTION @texte @debut @fin @resultat
AFFICHER @resultat
```

The program prints `café`. The letter `c` starts at byte 3, `é` occupies bytes 6 and 7 in UTF-8, and the space at byte 8 is excluded. Choose both indices at character boundaries to keep the result valid UTF-8.

Keep `0 <= debut <= fin <= byte length`. Invalid indices can stop the program. To extract everything from `@debut` to the end, replace `METTRE @fin 8` with `LONGUEUR @texte @fin`.

---

# 12. Memory copying

`COPIER` copies bytes from an address or an immediate into a destination slot, preserving the destination type.

Syntax:

```lg-sm
COPIER source destinationAddress
```

Example:

```lg-sm
EXECUTION

@source 0
@destination 1

TYPE @source TEXT
TYPE @destination TEXT

METTRE @source <Hello world>

COPIER @source @destination

AFFICHER @destination
```

Output:

```text
Hello world
```

The current implementation copies the value bytes. It does not automatically copy the type metadata.

---

# 13. Complete instruction reference

See [Immediate values](#immediate-values) for the input positions that accept `#`. Results and other write targets always require addresses.

## Imports

| Directive | Argument | Description |
|---|---|---|
| `IMPORT` | Path without `.sm` | Inserts a source file before parsing. |

## Memory and types

| Instruction | Arguments | Description |
|---|---|---|
| `@name` | Address or `PRO_ADDRESSE_LIBRE` | Declares a global address name. |
| `/name` | Address or `PRO_ADDRESSE_LIBRE` | Declares a local address name in the current call or main program. |
| `TAILLE_MEMOIRE` | Size | Initializes the memory tape. |
| `TYPE` | Address, Type | Sets the slot type. `TYPE @address NULL` resets it while preserving the bytes and allocation status. |
| `OBTENIR_TYPE` | Source, Destination | Writes the source type code (0–5) into an `ENTIER` slot. |
| `METTRE` | Address, Value | Assigns a value. |
| `CONVERTIRE` | Address, Type | Converts a value. |
| `ALLOUER` | Address | Marks memory as occupied. |
| `LOCAL` | Address | Reserves the slot until the function returns. |
| `LIBERER` | Address | Marks memory as free. |
| `LIBERATION` | Address | Frees the slot, resets its type to `NULL` and clears its stored bytes. |
| `EFFACER` | Address | Clears the stored bytes and preserves the type and allocation status. |
| `PRO_ADDRESSE_LIBRE` | None | Runtime helper returning a free address. |
| `COPIER` | Source, Destination | Copies stored bytes. |

## Lists

| Instruction | Arguments | Description |
|---|---|---|
| `METTRE_LISTE` | List, Index, Value | Writes one byte and grows the list if needed. |
| `RECUPERER_LISTE` | List, Index, Destination | Reads one byte from an existing position. |

## Input and output

| Instruction | Arguments | Description |
|---|---|---|
| `AFFICHER` | Input | Prints with newline. |
| `IMPRIMER` | Input | Prints without newline. |
| `ENTRER` | Destination address | Reads a full line, including spaces, into a `TEXT` slot. |
| `LIRE` | Path, Destination address | Reads a file from a `TEXT` path into a `TEXT` slot. |
| `ECRIRE` | Path, Content | Creates or overwrites a file. Both inputs must have type `TEXT`. |

## Arithmetic

| Instruction | Arguments |
|---|---|
| `AJOUTER` | A, B, Result |
| `SOUSTRAIRE` | A, B, Result |
| `MULTIPLIER` | A, B, Result |
| `DIVISER_ENTIER` | A, B, Result |

## Boolean and comparison

| Instruction | Arguments |
|---|---|
| `CONDITION_EGAL` | A, B, Result |
| `CONDITION_SUPERIEURE` | A, B, Result |
| `CONDITION_INFERIEURE` | A, B, Result |
| `BOOLEEN_ET` | A, B, Result |
| `BOOLEEN_OU` | A, B, Result |
| `BOOLEEN_NON` | A, Result |

## Control flow

| Instruction | Arguments | Description |
|---|---|---|
| `SI` | Condition | Executes if true. |
| `SINON` | Condition | Executes if false. |
| `AUTREMENT` | None | Runs the alternative branch of the current `SI` or `SINON` when the first branch was skipped. |
| `POUR` | Value | Evaluates the value once and opens a selection block. |
| `CAS` | Value | Starts a branch that matches the type and bytes of the selected value. |
| `DEFAUT` | None | Starts the optional fallback branch if no case matches. |
| `FIN` | None | Closes the innermost open `SI`, `SINON`, `POUR` or `REPETER` block. |
| `REPETER` | None | Starts an infinite loop. |
| `SAUT` | None | Exits the nearest `REPETER` or `POUR` in the current compiler. |
| `QUITTER` | Message | Stops the program with a runtime error using a `TEXT` message. |

## Functions and stacks

| Instruction | Arguments | Description |
|---|---|---|
| `FONCTION` | Name | Declares a function. |
| `EXECUTER` | Name | Calls a function. |
| `GOFUNC` | Go function name | Emits a direct Go call with no arguments. |
| `RETOUR` | None | Returns from a function. |
| `EMPILER` | Input | Pushes a typed value onto the normal stack. |
| `DEPILER` | Address | Pops from the normal stack. |
| `EMPILER_ARGUMENT` | Input | Pushes a typed value onto the argument stack. |
| `DEPILER_ARGUMENT` | Address | Pops from the argument stack. |

## Text operations

| Instruction | Arguments | Description |
|---|---|---|
| `CARATERE` | Index, Text, Result | Extracts a character. |
| `FUSIONER` | First text, Second text, Destination | Joins two `TEXT` inputs without a separator and writes to a `TEXT` slot. |
| `LONGUEUR` | Text, Destination | Stores the byte count of a `TEXT` input in an `ENTIER` slot. |
| `PORTION` | Text, Start, End, Destination | Extracts bytes from the start index up to but excluding the end index. |

---

# 14. Runtime implementation

The runtime is written in Go and provides the functions used by generated code.

Some important runtime functions:

| Runtime function | Purpose |
|---|---|
| `RT_Make_Mem()` | Initializes memory. |
| `RT_MAKE_ADDRESS(index)` | Wraps a numeric address as an `RT_ARGUMENT`. |
| `RT_GET_CONST(name)` | Resolves a global address as an `RT_ARGUMENT`. |
| `RT_Const_scope_maker(name, value)` | Binds a local name to an address in the current scope. |
| `RT_Get_scope_const(name)` | Resolves a local address as an `RT_ARGUMENT`. |
| `RT_ENTRER_SCOPE()` / `RT_RETOUR()` | Save and restore local names and release slots reserved with `LOCAL` on return. |
| `RT_MAKE_IMMEDIATE(typeCode, bytes)` | Creates a read-only `RT_ARGUMENT` with a type and value. |
| `RT_Set_value()` | Writes bytes into memory. |
| `RT_Get_value()` | Reads bytes from memory. |
| `RT_Set_List_Element()` | Writes a byte at a given index and fills any gaps with zeros. |
| `RT_Get_List_Element()` | Reads a byte at a given index into a destination slot. |
| `RT_Set_type()` | Sets a memory slot's type. |
| `RT_GetType()` | Retrieves a memory slot's type. |
| `RT_OBTENIR_TYPE()` | Writes the source type code into the destination slot. |
| `RT_QUITTER()` | Raises a Go panic with the message stored in a text slot. |
| `RT_Convert()` | Performs type conversion. |
| `RT_AJOUTER()` | Performs addition. |
| `RT_SOUSTRAIRE()` | Performs subtraction. |
| `RT_MULTIPLIER()` | Performs multiplication. |
| `RT_DIVISER_ENTIER()` | Performs integer division. |
| `RT_EMPILER()` | Pushes a memory slot. |
| `RT_DEPILER()` | Pops a memory slot. |
| `RT_ALLOUER()` | Allocates a slot. |
| `RT_LIBERER()` | Frees a slot. |
| `RT_LIBERATION()` | Frees a slot, resets its type to `NULL` and clears its value. |
| `RT_EFFACER()` | Clears the contents of a memory slot. |
| `RT_LIRE_FICHIER()` | Reads the file named in the first slot into the second slot. |
| `RT_ECRIRE_FICHIER()` | Writes the second slot's bytes to the file named in the first slot. |
| `RT_CHARATER()` | Extracts a character. |
| `RT_FUSION_TEXT()` | Concatenates two texts and stores the result in the destination slot. |
| `RT_LONGEUR()` | Counts the bytes in a text and stores the result as an integer. |
| `RT_PORTION_TEXT()` | Stores the byte range `[start, end)` of a text in the destination slot. |
| `RT_ENTRER()` | Reads a line from standard input and stores it without the line ending. |

---

# 15. Compiler limitations and roadmap

LG-SM is under active development.

## Implemented

- [x] Initial compiler
- [x] Go code generation
- [x] Runtime implementation
- [x] Address-based memory
- [x] Local address names (`/name`) and automatic slot cleanup (`LOCAL`)
- [x] Immediate values (`#`) for integers, text, characters and booleans
- [x] Integer type
- [x] Character type
- [x] Boolean type
- [x] Text type
- [x] Unset slot type (`NULL`)
- [x] Byte lists (`LISTE`, `METTRE_LISTE`, `RECUPERER_LISTE`)
- [x] Arithmetic operations
- [x] Boolean operations
- [x] Conditions
- [x] Loops
- [x] Functions
- [x] Direct calls to Go functions (`GOFUNC`)
- [x] Direct source file imports (`IMPORT`)
- [x] Normal stack
- [x] Argument stack
- [x] Memory allocation
- [x] Clearing memory slots (`EFFACER`)
- [x] Freeing and resetting memory slots (`LIBERATION`)
- [x] Reading files (`LIRE`)
- [x] Creating and overwriting files (`ECRIRE`)
- [x] Type conversion
- [x] Reading the type of a slot (`OBTENIR_TYPE`)
- [x] Stopping on an error (`QUITTER`)
- [x] Character extraction
- [x] Text concatenation (`FUSIONER`)
- [x] Text length in bytes (`LONGUEUR`)
- [x] Text extraction by byte range (`PORTION`)

## Planned

- [ ] DECIMALE type support
- [ ] Floating-point operations
- [ ] Self-hosting compiler

---

# 16. Design philosophy

LG-SM is designed to be a simple, explicit, and predictable intermediate language.

Its main characteristics are:

1. **Address-oriented:** Variables are accessed through memory addresses rather than traditional variable names.
2. **Explicit typing:** Memory slots have explicitly assigned types.
3. **Low-level operations:** Arithmetic, comparisons, memory operations, and control flow are represented by dedicated instructions.
4. **Compiler-oriented:** Every instruction is designed to be translated into Go.
5. **Runtime-based:** Complex operations are implemented by the Go runtime rather than directly in the source language.

The main purpose of LG-SM is to provide a bridge between LG-FR and Go, allowing LG-FR to generate a simpler intermediate representation without needing to generate Go code directly.
