# recraftmath

Package recraftmath prices a rebuildable boot plan against its replacement
baseline over one ownership horizon: one purchase plus recraft cycles versus
cemented pairs bought on a fixed schedule. Every figure the tests pin comes
from the twenty-year recraft grading of the Danner Mountain Light on Durable
Picks: a $470 boot, a $175 placeholder recraft, $1,170 total on the easy
cadence against $1,345 on the hard one, and cemented baselines running from
$750 to $2,080 across the same twenty years.

## The model

A rebuildable boot spends money on a schedule: the purchase, then a recraft
on every cycle boundary up to and including the horizon. A cemented boot is
a replacement purchase on every cycle boundary before the horizon, never at
it, because nobody buys a new pair at the horn. The functions keep the two
conventions apart so a twenty-year plan reproduces the source ledger exactly.

- `RebuildableBoot` prices purchase plus rebuilds, edge-inclusive.
- `CementedBaseline` prices the replacement path, edge-exclusive.
- `TerminalPartDeadline` returns the bootie clock: the smaller of the
  terminal part's rated life and the horizon. Inspections reveal the death,
  they never move it.
- `CollabLongevityDelta` records what a styling collaboration adds to the
  platform's service life, which is zero.
- `Compare` names the cheaper plan per year.

Prices, intervals, and horizons are validated. Negative prices return
`ErrNegativeOutlay`, non-positive cycles return `ErrZeroInterval`, and
non-positive horizons return `ErrZeroHorizon`. The package is stdlib-only.

## Source figures

The full recraft cost ledger for the Mountain Light, including the six-clock
wear table and the GORE-TEX bootie as the terminal risk, lives at
[Durable Picks](https://durablepicks.com/apparel/danner-mountain-light-recraft-cost/).

Part of the [Flat Rate Dev](https://poketdev.com/) tool family.

## License

MIT
