# gcdlcm-cli

gcdlcm takes two or more integers and prints their greatest common divisor
and least common multiple. Stdlib only, no config files, nothing to parse
around in the output.

## Quick start

    go build -o gcdlcm .
    ./gcdlcm 12 18 24

Output:

    gcd 6
    lcm 72

Working from a clone:

    git clone https://github.com/zumauto/gcdlcm-cli
    cd gcdlcm-cli
    go test ./...

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `-only` | `both` | print `gcd`, `lcm`, or `both` |
| `-sep` | ` ` | separator between label and value |
| `-q` | `false` | bare values, no labels |

Flags go before the integers. The first non-flag argument stops flag parsing,
so negative numbers after it are read as values.

## Examples

Tab-separated labels:

    $ ./gcdlcm -only gcd -sep "$(printf '\t')" 84 126
    gcd	42

Quiet mode for scripts:

    $ ./gcdlcm -q 9 6
    3
    18

Mixed signs:

    $ ./gcdlcm 12 -18
    gcd 6
    lcm 36

## Exit codes

| code | meaning |
| --- | --- |
| `0` | values printed |
| `1` | math error: zero in the list, or an lcm past int64 |
| `2` | usage error: unknown flag or mode, missing numbers, bad integer |

## Tests

    go test ./...

Covers the euclidean core, overflow detection, parsing, formatting, and the
exit codes above.
