# Stat calculator operation order probe

`CalcOrderProbe.java` builds modifier chains with the reference's
`Calculator.addFunc`, runs `Calculator.calc` and prints one row per chain.
`../../calc_order_oracle_test.go` replays each row through the Go calculator
and compares the result bit for bit.

Run `./run.sh` (Docker) to regenerate `../calc_order.golden`. `ACIS_JAVA`
overrides the reference source root.

Compiled unmodified from the reference: `Calculator`, the `basefuncs`
modifiers, the `FuncMAtkMod`, `FuncPAtkMod` and `FuncMDefMod` builtins, and
the enums they name.

Stubbed under `stub/`:

- `Creature`, `Player`: only the attributes, level modifier and occupied
  accessory slots the builtins read.
- `ItemInstance`: only what `FuncEnchant` reads.
- `Condition`: answers a fixed result.
- `L2Skill`: empty.
- `Formulas`: the STR, INT and MEN bonus tables, with their coefficients and
  initializer loops copied from the reference class.

## Row format

    <name> base=<v> [builtin=<matk|patk|mdef>,<attribute>,<levelMod>,<worn>] <modifier>... = <result>

Modifiers are listed in the order they are added to the calculator.
`<Op>:<value>` is one modifier; a trailing `:fail` gives it a condition that
does not hold. `Enchant:<level>` is the P.Def enchant bonus of an item at
that enchant level. `<attribute>` is the INT, STR or MEN the builtin reads;
`<worn>` is 1 for a player wearing all five accessories, else 0.
