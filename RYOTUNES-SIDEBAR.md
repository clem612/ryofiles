# Ryotunes 2.0.0 sidebar, reverse engineered

Source: the `v2.0.0` tag of `github.com/ryoku-dev/ryotunes`, specifically
`docs/DESIGN.md` sections "Window layout", "The Hub's language" and "Motion",
plus the frame table in this repo's `docs/lithic/layout.md`. The 2.0.0 client
is a Go rewrite; the old QML rail in the `main` and `v2.3` branches is 1.x and
is not the design to copy.

## What the 2.0.0 sidebar is

It is the Hub tree, not the old app rail. 272 wide, 72 folded. Each place is a
numbered line:

- the numeral in mono
- the name in spaced capitals
- a leader running to the right
- the Japanese gloss while glosses are on
- a count at the tail

The Playlists folder opens with a chevron that turns with overshoot. Its
leaves slide in one after another on a guide line with branch ticks, and the
covers stay visible. New playlist is the first leaf. Settings hangs its
sections under it as an outline whose current node grows.

One selection wash travels between lines and lands when it changes region. A
hover is a faint wash and a 2 dp lean, a press is deeper. The accent is kept
for the marks: numeral, glyph and index. A solid accent plane is only for a
toggle that is on.

The place numbers and glosses are fixed:

| Place | Number | Gloss |
|---|---|---|
| Home | 00 | 表紙 |
| Library | 01 | 書庫 |
| Radio | 02 | 放送 |
| Downloads | 03 | 保存 |
| Playlists | 04 | 曲集 |
| Settings | 05 | 設定 |
| Search | 06 | 検索 |
| Now playing | 07 | 再生 |
| Equalizer | 08 | 調音 |
| Diagnostics | 09 | none |

## Frame classes

Structure changes at 760 and 1100 dp, measured after the app's zoom.

| Class | Navigation |
|---|---|
| Expanded | the 272 tree stands beside the page; a toggle beside Back, or Ctrl B, folds it to 72 and back and remembers the choice |
| Medium | the rail stands alone; the toggle opens the full tree as a drawer over a scrim |
| Compact | the tree is gone; the places move to a 56 dp bottom bar |

The sidebar fold runs 272 to 72 over 240 ms OutCubic, with names out over the
first half and rail tiles in over the second. Drawers slide over a fading
scrim over 240 ms OutCubic; a scrim press, Escape or a choice puts them away.
Entering Compact closes a docked panel instead of letting it cover the page.

## What Ryofiles does now

Ryofiles borrows the language, not the destination list. `Sidebar.qml` keeps
our own places, Devices and Recent groups and uses the Hub's `TreeRow`, which
already draws the numeral, spaced capitals, leader, gloss, wash and lean.
Folding crossfades names out and rail glyphs in over the 240 ms OutCubic
animation. The toggle expands the rail to the full tree in place and remembers
the choice at every width. Compact uses the bottom bar.

A first version used a Medium sheet over a scrim. The screenshots showed the
tree text sitting on top of the file rows while the rail icons stayed frozen,
so that was removed in favour of the in-place fold.

A fold bug was found in Medium: hidden rows and the hidden group header still
took layout height, and the rail glyphs had mismatched sizes (20x40 for group
glyphs, 20x24 for leaves). Hidden rows now take zero height, spacing drops to
the rail rhythm, and every rail glyph is a uniform 40x40 tile centred on its
line. A layout probe confirmed the glyphs land at even 46 dp steps.

Counts are not shown yet because the sidebar has no listing data. That is the
one part of the 2.0.0 line shape still missing.
