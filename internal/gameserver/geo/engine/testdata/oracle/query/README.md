# Query oracle

`../../query_synthetic.golden` and `../../query_shipped.golden` hold "query TAB answer" lines
captured from the unmodified reference `GeoEngine` and `PathFinder` by `GeoQueryOracle.java`.
`query_oracle_test.go` and `query_oracle_geodata_test.go` replay them in order against the Go
engine.

| Golden | Geodata | Runs on CI |
| --- | --- | --- |
| `query_synthetic.golden` | a hand-made L2J region next to an unloaded one; the golden carries its blocks | yes |
| `query_shipped.golden` | the shipped L2OFF set and `doors.xml` | no (`ACIS_REQUIRE_DATAPACK=1`) |

No geodata file or region excerpt is committed: the shipped golden holds only query answers.

## Lines

| Query | Answer |
| --- | --- |
| `region x y`, `block bx by` | the synthetic region's tile and each block that is not flat at 0, as the L2J words the reference loaded |
| `object id gx gy gz height mask` | the overlay object built by `calculateGeoObject`: `gx,gy,gz,height,data` |
| `door id` | the same for a shipped door, shaped by the reference door loader's own code |
| `add id`, `remove id` | changes the overlay every later query sees |
| `cell gx gy z ignore` | nearest layer, layer below and layer above as `height/nswe`, not seeing object `ignore` |
| `height`, `move`, `valid` | `getHeight`, `canMoveToTarget`, `getValidLocation` |
| `see o oheight t theight ignore` | `canSee` from origin to target, then from target to origin |
| `path` | `findPath` as `cost;waypoint;...`, or `none` |
| `cutoff` | the same around ever longer walls, up to the search's iteration limit; only the reference search mode is held to it (#4791) |
| `trace kind o oheight t theight` | `result\|points\|lines` drawn into the debug packet by `canMove`, `getValidLocation`, `canSee` or `getValidFlyLocation`; a stroke is `label,rrggbb,colored,x,y,z[,x2,y2,z2]` |

The wire encoding of the debug packet has its own oracle
(`internal/gameserver/network/serverpackets/testdata/oracle/ProbePrimitive.java`).

## Method

`run.sh` compiles the reference sources as they are (`javac -sourcepath`) on
`eclipse-temurin:21-jdk-alpine` with the reference checkout and datapack mounted read-only.
The door loader builds a live `Door` for each entry, so its geodata shaping (from
`final int posX` through `set.set("geoData", ...)` in `DoorData.parseDocument`) is cut verbatim
into `DoorShape.java.tmpl`; the probe reads the XML attributes and footprint bounds itself.
Configuration values are the shipped `geoengine.properties` ones. Captured 2026-12-10 from outer
repository revision `55ff8a4e` of `aCis_gameserver/java`.

The shipped capture picks its closed doors itself: 19210008 (Gludio castle station), the first
door standing over a lower layer, and the first two doors changing a common cell. Eye-height
sight pairs are drawn with a fixed seed around six places; 120 of them answer differently from
the same sight at height 0.

## Divergences

`../../query_divergence.golden` holds owner-approved answers that differ from the reference, in
the same line format.

- The one `trace fly` line (#4846): the flight sinks through the top of an overlay object inside
  its target cell. The reference checks only the borders the line crosses and reaches the target;
  here it stops where it entered that cell, and draws the same strokes plus the red square on
  that cell.

## Regenerating

```sh
ACIS_ROOT=/path/to/acis_public internal/gameserver/geo/engine/testdata/oracle/query/run.sh
```
