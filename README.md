# NEW-LG_FR

**LG-FR** est un langage expérimental qui permet de déclarer des variables et d’écrire des calculs en français. Son compilateur produit du **LG-SM**, un langage intermédiaire où la mémoire et les opérations sont explicites. Un deuxième compilateur traduit le LG-SM en Go.

```text
AFFICHER <hello, > + (<world> + <!>).
```

Cet exemple assemble trois morceaux de texte et affiche `hello, world!`. Pour essayer un programme interactif, lancer [la calculatrice `first.lfr`](#aller-du-lg-fr-au-résultat).

```text
LG-FR (.lfr) ──► LG-SM (.sm) ──► Go (.go) ──► Exécutable
```

**État du projet** — Le compilateur LG-FR gère les variables typées, les calculs entiers, la concaténation, la saisie au clavier, les conversions et l’affichage avec ou sans saut de ligne. LG-SM propose aussi les conditions, la sélection par `POUR` et `CAS`, les boucles, les fonctions avec variables locales, les piles, les listes et les fichiers. Le générateur de code de LG-SM est lui-même écrit en LG-SM.

[Premiers pas](#premiers-pas) · [LG-FR](#lg-fr) · [Compilation détaillée](#compilation-détaillée) · [LG-SM](#lg-sm) · [Variables locales](#variables-locales) · [Appels Go](#appels-go) · [Commandes](#commandes) · [Auto-hébergement](#auto-hébergement) · [Ancien interpréteur](#ancien-interpréteur-lg-fr) · [Comparatif](#interpréteur-ou-compilateur) · [Dépannage](#dépannage) · [Référence LG-SM](lg-SM%20compiler/doc.md)

## Premiers pas

Installer **Git** et **Go 1.25.5 ou supérieur**. Les deux compilateurs ont chacun leur propre module Go. Au premier lancement, Go peut avoir besoin d’une connexion pour télécharger les dépendances.

```sh
git clone https://github.com/scratcheurs25/NEW-LG_FR.git
cd NEW-LG_FR
go version
```

Sauf indication contraire, lancer les commandes **depuis la racine du dépôt**. L’option `go -C` place Go dans le dossier du compilateur pour la durée de la commande. Les guillemets autour des chemins contenant des espaces sont importants.

### Afficher un premier message

Le fichier [hello_world.sm](lg-SM%20compiler/LG-SM_program/hello_world.sm) permet d’essayer directement le deuxième compilateur.

```text
EXECUTION
TAILLE_MEMOIRE 1024

AFFICHER #<hello, world!>
```

```sh
go -C "lg-SM compiler" run . --filename LG-SM_program/hello_world.sm --output out/bonjour.go
go run "lg-SM compiler/out/bonjour.go"
```

La première commande génère un fichier Go et affiche le journal de compilation. La seconde exécute le programme et affiche `hello, world!`.

Pour conserver un exécutable, lancer `go build -o bonjour.exe "lg-SM compiler/out/bonjour.go"` sous Windows ou `go build -o bonjour "lg-SM compiler/out/bonjour.go"` sous Linux et macOS.

### Aller du LG-FR au résultat

Sous Windows, [pipeline.bat](pipeline.bat) compile et lance un fichier `.lfr` en une seule commande. Depuis la racine du dépôt, essayer [first.lfr](lg-FR%20compiler/first.lfr) dans PowerShell.

```powershell
.\pipeline.bat "lg-FR compiler\first.lfr"
```

Saisir `5` et `7` en validant chaque nombre avec **Entrée**. La calculatrice affiche `12`. Elle lit deux lignes, les convertit en entiers, additionne les valeurs et convertit le résultat en texte. Voir [Saisie et affichage](#saisie-et-affichage) pour le détail des instructions.

Le script accepte un chemin relatif ou absolu. Il utilise les sources actuelles des deux compilateurs et laisse le terminal disponible pour `ENTRER`. Les fichiers `.sm`, `.go` et `.exe` temporaires sont supprimés à la fin de l’exécution.

Pour conserver les fichiers intermédiaires ou exécuter le programme sur un autre système, lancer les trois étapes séparément.

```sh
go -C "lg-FR compiler" run . --filename first.lfr --output "../lg-SM compiler/out/first.sm"
go -C "lg-SM compiler" run . --filename out/first.sm --output out/first.go
go run "lg-SM compiler/out/first.go"
```

La dernière commande exécute le programme. Ouvrir `lg-SM compiler/out/first.sm` pour examiner les instructions produites par le compilateur LG-FR.

## LG-FR

Un fichier `.lfr` contient des instructions terminées par un point. Écrire les mots-clés en majuscules et conserver le `à` accentué de `METTRE`. Enregistrer le fichier en UTF-8.

### Déclarer et modifier une variable

Le [générateur LG-FR](lg-FR%20compiler/generator/generator.go) mémorise le type de chaque variable déclarée. Il utilise cette information pour traduire `+` en addition pour les entiers ou en concaténation pour les textes.

```text
VARIABLE total TYPE ENTIER.
METTRE total à 16.
METTRE total à total + 1.
AFFICHER total COMME TEXT.
```

Le programme affiche `17`. La troisième ligne lit la valeur de `total` avant de lui affecter le résultat du calcul.

| Instruction | Effet |
|---|---|
| `VARIABLE total TYPE ENTIER.` | Réserve une case nommée `total` de type entier. |
| `METTRE total à 42.` | Affecte une valeur à cette case. |
| `METTRE total à -(5 * 2).` | Calcule une expression, puis affecte le résultat. |

### Saisie et affichage

`IMPRIMER` laisse le curseur à la suite du message. `ENTRER` lit une ligne de texte, espaces compris. `AFFICHER` termine la ligne après avoir écrit le résultat.

```text
IMPRIMER <Ton nom ? >.
VARIABLE nom TYPE TEXT.
METTRE nom à ENTRER.
AFFICHER <Bonjour > + nom.
```

Avec la saisie `Alice Dupont`, le programme affiche `Bonjour Alice Dupont`.

Pour additionner deux nombres, convertir chaque saisie avec `COMME ENTIER`. L’opérateur `+` additionne alors les deux entiers. Après conversion du résultat avec `COMME TEXT`, `+` permet de l’ajouter au message.

```text
VARIABLE a TYPE ENTIER.
VARIABLE b TYPE ENTIER.
IMPRIMER <Premier nombre ? >.
METTRE a à ENTRER COMME ENTIER.
IMPRIMER <Second nombre ? >.
METTRE b à ENTRER COMME ENTIER.
METTRE a à a + b.
AFFICHER <Somme > + a COMME TEXT.
```

```text
Premier nombre ? 5
Second nombre ? 7
Somme 12
```

### Calculs et priorités

```text
VARIABLE total TYPE ENTIER.
METTRE total à 2 + 3 * 4.

VARIABLE groupe TYPE ENTIER.
METTRE groupe à (2 + 3) * 4.

VARIABLE quotient TYPE ENTIER.
METTRE quotient à 17 / 5.

VARIABLE reste TYPE ENTIER.
METTRE reste à 8 - 3 - 1.
```

| Variable | Calcul effectué | Valeur |
|---|---|---:|
| `total` | `2 + (3 * 4)` | 14 |
| `groupe` | `(2 + 3) * 4` | 20 |
| `quotient` | `17 / 5` en division entière | 3 |
| `reste` | `(8 - 3) - 1` | 4 |

Les parenthèses regroupent les calculs. Le signe unaire `-` est prioritaire sur `*` et `/`, qui sont prioritaires sur `+` et la soustraction. Les opérations binaires de même priorité sont traitées de gauche à droite.

### Limites actuelles

- Pour grouper des variables dans une expression, laisser des espaces à l’intérieur des parenthèses. Par exemple, écrire `( a + b )`. La forme `(a + b)` peut provoquer une erreur de parenthèse.
- Les conditions, les boucles et les fonctions restent disponibles directement en LG-SM ou dans l’ancien interpréteur LG-FR.
- Le compilateur LG-FR génère actuellement une mémoire de **1 024 cases**. Certaines erreurs de syntaxe interrompent la compilation avec un `panic` Go.

## Compilation détaillée

### 1. Découper le texte en tokens

Le [tokenizer LG-FR](lg-FR%20compiler/tokenizer/tokenizer.go) sépare les mots, les nombres, les opérateurs, les parenthèses et les points. Pour `METTRE hello à -(5 * 2).`, la suite des tokens est la suivante.

```text
METTRE  IDENTIFIANT("hello")  à  -  (  NOMBRE(5)  *  NOMBRE(2)  )  .
```

### 2. Construire l’arbre syntaxique (AST)

Le [parseur LG-FR](lg-FR%20compiler/parser/parser.go) regroupe les tokens jusqu’au point final. Sa fonction `make_Expr_node` analyse récursivement les parenthèses, puis assemble les opérations selon leur priorité. Chaque nœud contient un token et ses enfants.

```text
PROGRAMME
├── VARIABLE
│   └── IDENTIFIANT "hello"
│       └── TYPE
│           └── ENTIER
└── METTRE
    └── IDENTIFIANT "hello"
        └── à
            └── SOUSTRACTION
                └── MULTIPLICATION
                    ├── NOMBRE 5
                    └── NOMBRE 2
```

Le nœud `SOUSTRACTION` possède ici un seul enfant. Il représente la négation du produit. Une soustraction comme `8 - 3` possède deux enfants.

### 3. Générer les instructions LG-SM

Dans le [générateur LG-FR](lg-FR%20compiler/generator/generator.go), `Transform` écrit l’en-tête du programme et appelle `makeNodeInstruction` pour chaque instruction. Pour un calcul, `exprToCode` renvoie trois éléments.

1. Les instructions à exécuter avant l’affectation.
2. La valeur immédiate ou l’adresse qui contient le résultat.
3. Les instructions de libération à exécuter après la copie du résultat.

Voici le code LG-SM généré pour `VARIABLE hello TYPE ENTIER.` suivi de `METTRE hello à -(5 * 2).` Il illustre la gestion des cases temporaires.

```text
EXECUTION
TAILLE_MEMOIRE 1024
@hello PRO_ADDRESSE_LIBRE
ALLOUER @hello
TYPE @hello ENTIER
@0 PRO_ADDRESSE_LIBRE
ALLOUER @0
TYPE @0 ENTIER
@1 PRO_ADDRESSE_LIBRE
ALLOUER @1
TYPE @1 ENTIER
MULTIPLIER #5 #2 @1
SOUSTRAIRE #0 @1 @0
COPIER @0 @hello
LIBERATION @1
LIBERATION @0
```

`@1` reçoit le produit `10`. Le générateur traduit la négation en `0 - 10` et stocke `-10` dans `@0`. La copie vers `@hello` a lieu avant la libération des deux cases temporaires.

### 4. Produire et exécuter le Go

Le [compilateur LG-SM](lg-SM%20compiler/lg-sm.go) développe les imports, analyse chaque ligne et transmet les instructions au générateur `CSM_Transform`. Celui-ci émet des appels Go comme `RT_MULTIPLIER` et `RT_SOUSTRAIRE`. Par défaut, le fichier Go inclut aussi le [runtime](lg-SM%20compiler/runtime/runtime.Cgo) qui gère les cases mémoire, les piles et les entrées-sorties.

Go peut ensuite exécuter ce fichier avec `go run` ou produire un exécutable avec `go build`. Une fois compilé, le programme de démonstration n’a plus besoin des deux compilateurs pour fonctionner.

## LG-SM

Le langage intermédiaire s’utilise aussi seul. Un fichier `.sm` contient généralement une instruction par ligne. `EXECUTION` ouvre le programme principal et `TAILLE_MEMOIRE` fixe le nombre de cases disponibles.

### Adresses et valeurs

| Écriture | Signification |
|---|---|
| `@total` | Nom global associé à une adresse mémoire. |
| `/total` | Nom local au programme principal ou à l’appel de fonction en cours. |
| `5` | Dans un argument d’adresse, désigne la case d’indice 5. |
| `#5` | Entier immédiat de valeur 5, utilisable en lecture. |
| `#<Bonjour tout le monde>` | Texte immédiat, espaces compris. |
| `#'A'`, `#vrais`, `#faux` | Caractère ou booléen immédiat. |

`METTRE @total 5` écrit la valeur littérale 5. `COPIER 5 @total` copie le contenu de la case 5. `COPIER #5 @total` copie la valeur immédiate 5. Cette distinction permet de lire le code produit par le générateur LG-FR.

- `@total PRO_ADDRESSE_LIBRE` associe un nom à la première case libre. `ALLOUER @total` réserve ensuite cette case.
- `TYPE @total ENTIER` définit son type. `CONVERTIRE @total TEXT` convertit la valeur en texte dans la même case.
- `EFFACER` vide une case. `LIBERER` la rend disponible. `LIBERATION` la libère, efface sa valeur et remet son type à `NULL`.

### Variables locales

En LG-SM, une fonction peut utiliser le même nom `/message` que le programme principal. Chaque appel possède ses propres noms locaux, y compris lorsqu’une fonction s’appelle elle-même. À la fin de l’appel, `RETOUR` rétablit les noms de l’appelant. Les blocs `SI`, `SINON`, `POUR` et `REPETER` conservent la portée courante.

**Le préfixe détermine la portée du nom. L’instruction de réservation détermine quand la case sera libérée.**

| Déclaration | Réservation | Effet |
|---|---|---|
| `/message PRO_ADDRESSE_LIBRE` | `LOCAL /message` | Le nom est propre à l’appel. `RETOUR` vide la case, remet son type à `NULL` et la libère. |
| `/message PRO_ADDRESSE_LIBRE` | `ALLOUER /message` | Le nom reste local. Utiliser `LIBERATION /message` pour vider et libérer la case, notamment dans le programme principal. |
| `@message PRO_ADDRESSE_LIBRE` | `LOCAL @message` | Le nom reste global, même après la libération de la case par `RETOUR`. |

Une déclaration comme `/message 0` donne un nom à une adresse fixe. Si deux noms désignent la case 0, ils partagent la même valeur. Pour isoler les valeurs, chercher une case libre et la réserver aussitôt.

#### Un même nom dans le programme principal et dans une fonction

Enregistrer cet exemple dans `lg-SM compiler/out/portee.sm`, puis lancer les commandes depuis la racine du dépôt.

```text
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

```sh
go -C "lg-SM compiler" run . --filename out/portee.sm --output out/portee.go
go run "lg-SM compiler/out/portee.go"
```

```text
fonction
principal
```

Le programme principal réserve la case 0. Quand `saluer` démarre, la première case libre est donc la case 1. Après `RETOUR`, la case 1 est libre et `AFFICHER /message` relit la case 0. La [référence LG-SM](lg-SM%20compiler/doc.md#local-variables) détaille la gestion des noms locaux.

### Choisir une branche avec `POUR`, `CAS` et `DEFAUT`

Enregistrer cet exemple dans `lg-SM compiler/out/choix.sm`. Il lit une commande au clavier et exécute la première branche qui correspond à la saisie.

```text
EXECUTION
TAILLE_MEMOIRE 1
@commande 0
TYPE @commande TEXT
ENTRER @commande

POUR @commande
CAS #<ouvrir>
    AFFICHER #<Ouverture>
CAS #<fermer>
    AFFICHER #<Fermeture>
DEFAUT
    AFFICHER #<Commande inconnue>
FIN
```

```sh
go -C "lg-SM compiler" run . --filename out/choix.sm --output out/choix.go
go run "lg-SM compiler/out/choix.go"
```

Avec `ouvrir`, le programme affiche `Ouverture`. Avec `fermer`, il affiche `Fermeture`. Toute autre entrée déclenche `DEFAUT`. Cette branche est facultative.

Un seul `FIN` ferme tout le bloc. La branche choisie se termine automatiquement, sans `SAUT`. Les opérandes de `POUR` et de `CAS` peuvent être des adresses ou des valeurs immédiates. Par exemple, `CAS #1` compare avec le nombre 1, tandis que `CAS 1` lit la case 1. La [référence LG-SM](lg-SM%20compiler/doc.md#74-pour-cas-and-defaut) détaille les comparaisons et les limites actuelles.

### Exemple avec boucle et fonction importée

Enregistrer ce programme dans `lg-SM compiler/out/decompte.sm`. Il utilise la fonction `AFFICHER_ENTIER` de [Print.sm](lg-SM%20compiler/LG-SM_program/Print.sm).

```text
IMPORT LG-SM_program/Print

EXECUTION
TAILLE_MEMOIRE 3

@compteur PRO_ADDRESSE_LIBRE
ALLOUER @compteur
TYPE @compteur ENTIER
METTRE @compteur 3

@fini PRO_ADDRESSE_LIBRE
ALLOUER @fini
TYPE @fini BOOLEEN

REPETER
    CONDITION_EGAL @compteur #0 @fini
    SI @fini
        AFFICHER #<Terminé !>
        SAUT
    FIN
    EMPILER_ARGUMENT @compteur
    EXECUTER AFFICHER_ENTIER
    SOUSTRAIRE @compteur #1 @compteur
FIN
```

```sh
go -C "lg-SM compiler" run . --filename out/decompte.sm --output out/decompte.go
go run "lg-SM compiler/out/decompte.go"
```

```text
3
2
1
Terminé !
```

`EMPILER_ARGUMENT` transmet la valeur du compteur à la fonction. Celle-ci la récupère dans une troisième case, la convertit en texte et l’affiche. Le compteur reste entier pour la soustraction suivante.

Chaque `FIN` ferme le dernier bloc `SI`, `SINON`, `POUR` ou `REPETER` encore ouvert. Ici, le premier `FIN` ferme la condition et le second relance la boucle. Quand le compteur atteint zéro, `SAUT` quitte la boucle.

Le [préprocesseur](lg-SM%20compiler/parser/prepare.go) lit les lignes commençant par `IMPORT ` en première colonne. Il ajoute lui-même `.sm` au chemin et cherche le fichier depuis le dossier de lancement du compilateur. L’expansion se fait en une seule passe.

### Autres exemples du dépôt

| Fichier | À observer |
|---|---|
| [local.sm](lg-SM%20compiler/LG-SM_program/local.sm) | Déclaration de `/adresse` dans le programme principal, réservation avec `ALLOUER` et affichage de `hello world`. |
| [library_import_test.sm](lg-SM%20compiler/LG-SM_program/library_import_test.sm) | Passage de l’entier 10 à une fonction importée. |
| [test_fonc.sm](lg-SM%20compiler/LG-SM_program/test_fonc.sm) | Déclaration avec `FONCTION`, appel avec `EXECUTER` et retour. |
| [test.sm](lg-SM%20compiler/LG-SM_program/test.sm) | Saisie de deux nombres et calcul d’une puissance par multiplications successives. Utiliser un exposant positif. |
| [test_list.sm](lg-SM%20compiler/LG-SM_program/test_list.sm) | Écriture et lecture d’un octet à un indice donné. |
| [test_file.sm](lg-SM%20compiler/LG-SM_program/test_file.sm) | Lecture de `out/test.txt`. Exécuter le programme depuis `lg-SM compiler`. |

La [référence complète des instructions LG-SM](lg-SM%20compiler/doc.md) détaille les types, les piles, les opérations sur les textes, les fichiers et les structures de contrôle.

## Appels Go

`GOFUNC INCREMENT` émet un appel Go à `INCREMENT()`. Pour essayer [test_go_libs.sm](lg-SM%20compiler/LG-SM_program/test_go_libs.sm), enregistrer le code suivant dans `lg-SM compiler/out/increment.go`. La fonction d’exemple dans [out/libs.go](lg-SM%20compiler/out/libs.go) est actuellement commentée.

```go
package main

func INCREMENT() {
    n := RT_POP(&RT_ARG_STACK)
    n.Value = RT_Int_to_byte(RT_Byte_to_int(n.Value) + 1)
    RT_ARG_STACK = append(RT_ARG_STACK, n)
}
```

La fonction dépile un entier, augmente sa valeur de 1 et le replace sur la pile des arguments. Compiler ensemble les deux fichiers Go du même dossier.

```sh
go -C "lg-SM compiler" run . --filename LG-SM_program/test_go_libs.sm --output out/appel.go
go -C "lg-SM compiler" run out/appel.go out/increment.go
```

Le programme affiche `0` puis `1`, chacun sur sa propre ligne.

## Commandes

### Construire les compilateurs

Les exemples précédents utilisent `go run .` pour travailler directement avec les sources. Pour construire des exécutables réutilisables sous Windows, lancer les commandes suivantes. La seconde remplace le binaire `lg-sm.exe` fourni dans le dépôt.

```powershell
go -C "lg-FR compiler" build -o lg-fr.exe .
go -C "lg-SM compiler" build -o lg-sm.exe .
```

Sous Linux ou macOS, utiliser `-o lg-fr` et `-o lg-sm`. Les scripts `.bat` sont réservés à Windows.

### Options de compilation

| Option | Compilateur | Rôle |
|---|---|---|
| `--filename` | Les deux | Chemin du fichier source, obligatoire. |
| `--output` | Les deux | Fichier à créer ou à remplacer, obligatoire. LG-FR écrit du LG-SM et LG-SM écrit du Go. |
| `--help` | Les deux | Affiche l’aide de la ligne de commande. |
| `--debug-ast` | LG-FR | Option déclarée. Dans la version actuelle, l’arbre est affiché systématiquement. |
| `--log` | LG-SM | Enregistre le journal de compilation dans un fichier. |
| `--Libs` | LG-SM | Génère une bibliothèque à partir de fonctions LG-SM. |
| `--package` | LG-SM | Choisit le nom du paquet Go. La valeur par défaut est `main`. |
| `--NoRuntime` | LG-SM | Omet le runtime du résultat. Le compilateur lit quand même `runtime/runtime.Cgo` au démarrage et force actuellement le paquet `main` dans ce mode. |

### Scripts Windows

Pour un fichier `.lfr`, utiliser [pipeline.bat](pipeline.bat) comme dans [les premiers pas](#aller-du-lg-fr-au-résultat). Pour un fichier `.sm`, utiliser [compile.bat](lg-SM%20compiler/compile.bat).

Depuis PowerShell à la racine du dépôt, ces commandes utilisent le `lg-sm.exe` présent dans le dossier du compilateur.

```powershell
Push-Location "lg-SM compiler"
.\compile.bat LG-SM_program\hello_world.sm
.\compile.bat LG-SM_program\hello_world.sm out\simple.go --noGoComp
Pop-Location
```

Le premier appel génère `out/main.go`, construit `out/main.exe` et l’exécute depuis `out`. Le second s’arrête après la génération du Go. Dans [compile.bat](lg-SM%20compiler/compile.bat), `--Libs` ajoute `out/libs.go` à la construction Go et `--IsLibs` transmet `--Libs` au compilateur LG-SM.

## Auto-hébergement

Le [générateur LG-SM](lg-SM%20compiler/self_hosting/generator.sm) est écrit dans le langage qu’il compile. Sa [version traduite en Go](lg-SM%20compiler/generator/generator.go) est incluse dans le dépôt. Elle permet de construire le compilateur avec Go, puis de lui demander de traduire à nouveau son propre générateur. Le [parseur](lg-SM%20compiler/parser/parser.go) et le point d’entrée restent écrits en Go. L’auto-hébergement est donc partiel.

Pour vérifier cette étape sans écraser le générateur utilisé par le projet, produire un fichier séparé et le comparer à la version suivie par Git.

```sh
go -C "lg-SM compiler" run . --filename self_hosting/generator.sm --output out/generator_check.go --package generator --Libs
go -C "lg-SM compiler" build out/generator_check.go
git diff --no-index --ignore-space-at-eol "lg-SM compiler/generator/generator.go" "lg-SM compiler/out/generator_check.go"
```

Si la comparaison n’affiche rien, les deux fichiers correspondent à la différence éventuelle des fins de ligne près.

> [!WARNING]
> Le script Windows [self_compile.bat](lg-SM%20compiler/self_compile.bat) remplace directement `generator/generator.go` puis reconstruit `lg-sm.exe`. Vérifier les modifications locales avant de le lancer depuis `lg-SM compiler`.

## Ancien interpréteur LG-FR

La [première version de LG-FR](old%20lg-fr%20interpreter/README.md) visait à faciliter le passage de la programmation par blocs, comme dans Scratch, à la programmation textuelle en français. Elle est conservée dans [old lg-fr interpreter](old%20lg-fr%20interpreter) avec ses exemples et son [fichier de coloration pour Notepad++](old%20lg-fr%20interpreter/notepad%2B%2B.xml).

### Interpréteur ou compilateur

Les deux versions lisent des fichiers `.lfr`. Pour choisir laquelle utiliser, le tableau compare ce qu’on peut écrire **directement en LG-FR**. Les instructions propres au langage intermédiaire LG-SM sont présentées [plus haut](#lg-sm).

| Critère | Ancien interpréteur LG-FR | Nouveau compilateur LG-FR |
|---|---|---|
| Exécution | [Python](old%20lg-fr%20interpreter/main.py) lit et exécute les instructions du fichier. | [LG-FR](lg-FR%20compiler/LG-FR.go) produit du LG-SM, puis LG-SM produit du Go. |
| Prérequis | Python 3.10 ou supérieur à chaque lancement. | Go 1.25.5 ou supérieur pour construire le programme. L’exécutable obtenu fonctionne sans Go ni Python. |
| Analyse du code | Découpage aux points et évaluation des expressions à la demande. | Découpage en tokens, construction d’un arbre syntaxique (AST), puis génération de code. |
| Texte et affichage | `AFFICHER` ajoute un saut de ligne. `IMPRIMER` garde le curseur sur la même ligne. | `AFFICHER` et `IMPRIMER` ont le même comportement. `+` assemble deux textes. |
| Saisie au clavier | `ENTRER` lit une ligne. `ENTRER COMME ENTIER` la convertit en entier. | [`ENTRER` et `COMME ENTIER`](#saisie-et-affichage) permettent de lire du texte ou un entier. |
| Variables | `VARIABLE` et `METTRE` permettent de déclarer, lire et modifier une valeur. | `VARIABLE` réserve une case typée. `METTRE` peut [réutiliser la valeur de la variable](#déclarer-et-modifier-une-variable) dans le calcul. |
| Division | `17 / 5` donne `3.4`. | La division entière `17 / 5` donne `3`. |
| Conditions et boucles | `SI … ALORS`, `SINON`, `REPETER`, `STOP` et `FIN`. | Disponibles en LG-SM. |
| Fonctions | `FONCTION` et `EXECUTER` avec passage d’arguments. | Disponibles en LG-SM. |
| Exemple à essayer | [puissance.lfr](old%20lg-fr%20interpreter/puissance.lfr) pour la saisie et les boucles. | [first.lfr](lg-FR%20compiler/first.lfr) pour additionner deux nombres saisis au clavier. |

Avec `AFFICHER (17 / 5) COMME TEXT.`, l’interpréteur affiche `3.4` et le compilateur affiche `3`. La différence vient de la division, qui a lieu avant la conversion en texte.

### Essayer un programme interactif

L’interpréteur utilise **Python 3.10 ou supérieur** pour la syntaxe `match` / `case`. Il fonctionne avec la bibliothèque standard de Python, sans installer Go. Enregistrer ces deux lignes dans `bonjour.lfr` à la racine du dépôt.

```text
AFFICHER <Quel est ton nom ?>.
AFFICHER <Bonjour > + ENTRER.
```

Depuis la racine, lancer la commande adaptée au système.

| Système | Commande |
|---|---|
| Windows avec Python 3.13 | `py -3.13 "old lg-fr interpreter/main.py" bonjour.lfr` |
| Linux ou macOS | `python3 "old lg-fr interpreter/main.py" bonjour.lfr` |

Si on saisit `Alice`, le programme affiche `Bonjour Alice`. Les chevrons délimitent le texte, `ENTRER` lit la saisie et `+` assemble les deux chaînes.

### Comment le programme est exécuté

Dans [main.py](old%20lg-fr%20interpreter/main.py), `eval` découpe le fichier à chaque point. Un compteur indique l’instruction à exécuter. `eval_line` traite son mot-clé et renvoie la position suivante. `eval_expr` calcule les expressions à la demande. Pour une boucle `REPETER`, `FIN` ramène le compteur au début du bloc et `STOP` le fait sortir de la boucle.

Le programme [puissance.lfr](old%20lg-fr%20interpreter/puissance.lfr) illustre ce mécanisme. Il lit deux nombres avec `ENTRER COMME ENTIER`, puis multiplie un résultat initialisé à 1 par la base à chaque tour. Utiliser un **exposant strictement positif**, car le test d’arrêt arrive après la première multiplication.

```powershell
py -3.13 "old lg-fr interpreter/main.py" "old lg-fr interpreter/puissance.lfr"
```

Saisir `2`, puis `3`, en validant chaque nombre avec Entrée. Le programme affiche `8`. Pour découvrir les appels de fonctions, [test_program.lfr](old%20lg-fr%20interpreter/test_program.lfr) appelle trois fois la fonction `hello_world`.

> [!NOTE]
> L’ancien interpréteur lit les fichiers avec l’encodage par défaut du système. Sa vérification du `à` de `METTRE` dépend de cet encodage. Les exemples fournis avec `METTRE` ont fonctionné sous Windows avec la page de codes 1252. En mode UTF-8, ils peuvent déclencher `TypeError: METTRE doit avoir un à`. L’exemple `bonjour.lfr` ci-dessus fonctionne dans les deux modes.

## Dépannage

| Symptôme | Vérification |
|---|---|
| Go ne trouve pas de `go.mod` | Le dépôt contient deux modules. Utiliser `go -C "lg-FR compiler"` ou `go -C "lg-SM compiler"` suivi de la commande Go. |
| `ENTRER COMME ENTIER` interrompt le programme | Saisir un entier par ligne, sans espaces ni décimales. Une saisie vide ou non numérique provoque une erreur de conversion. |
| `runtime/runtime.Cgo` ou un fichier importé est introuvable | Vérifier le dossier de lancement du compilateur LG-SM et le chemin de l’import sans extension. |
| Une variable locale contient une valeur inattendue | Vérifier la casse, le préfixe et l’ordre des lignes. Déclarer `/nom` dans la [portée courante](#variables-locales) avant de l’utiliser. `LOCAL /nom` réserve la case associée à un nom déjà déclaré. |
| Le programme LG-FR ne produit aucune sortie visible | Utiliser `AFFICHER` et exécuter le fichier Go généré comme dans les [premiers pas](#premiers-pas). |
| Go signale `main redeclared` ou des symboles `RT_` redéclarés | Le dossier `out` peut contenir plusieurs programmes avec leur propre runtime. Indiquer uniquement les fichiers du programme voulu à `go run` ou `go build`. |
| Go signale `undefined: INCREMENT` | Inclure le fichier qui définit la fonction dans la même commande Go que le programme généré. Voir [Appels Go](#appels-go). |

## Contribuer

### Repères dans le dépôt

| Dossier | Contenu |
|---|---|
| [lg-FR compiler](lg-FR%20compiler) | Point d’entrée `LG-FR.go`, analyse lexicale, construction de l’AST et génération du LG-SM. |
| [old lg-fr interpreter](old%20lg-fr%20interpreter) | Ancien interpréteur Python, programmes `.lfr` et documentation d’origine. |
| [lg-SM compiler](lg-SM%20compiler) | Point d’entrée `lg-sm.go`, analyse des instructions, génération du Go et runtime. |
| [LG-SM_program](lg-SM%20compiler/LG-SM_program) | Exemples et bibliothèque d’affichage. |
| [self_hosting](lg-SM%20compiler/self_hosting) | Sources LG-SM du générateur et fonction `QUOTE` pour les chaînes Go. |
| [out](lg-SM%20compiler/out) | Programmes générés, données d’exemple et fonctions Go complémentaires. |

### Signaler ou corriger un problème

Pour signaler un problème, joindre un programme minimal `.lfr` ou `.sm`, la commande utilisée, la sortie attendue et la sortie obtenue. La version de Go et le système d’exploitation aident à reproduire le problème.

Pour une modification du générateur LG-FR, comparer le fichier `.sm` produit et le résultat après exécution. Pour une instruction LG-SM, vérifier le [parseur](lg-SM%20compiler/parser/parser.go), le [générateur](lg-SM%20compiler/self_hosting/generator.sm), le [runtime](lg-SM%20compiler/runtime/runtime.Cgo) et la [documentation](lg-SM%20compiler/doc.md).
