<!-- KeePassXC database icon set (68 standard icons, ids 0-67).
     Redrawn as compact SVG paths for a clean-room implementation.
     Palette follows the classic KeePassXC icon colors. -->
<script lang="ts">
  let { id = 0, size = 16 }: { id?: number; size?: number } = $props()

  // Simple, readable pictograms per icon id. Each is a 24x24 viewBox glyph.
  const glyphs: Record<number, string> = {
    0: 'M4 4h16v5H4z M4 11h16v9H4z',                              // password/key
    1: 'M12 2l3 7h7l-5.5 4.5L18 21l-6-4-6 4 1.5-7.5L2 9h7z',        // star
    2: 'M12 3v10 M8 9l4 4 4-4 M4 19h16',                            // download
    3: 'M6 3h12v18H6z M9 7h6 M9 11h6',                              // PDA
    4: 'M4 5h16v12H4z M8 21h8 M12 17v4',                             // monitor/screen
    5: 'M4 6h16v12H4z M9 6l1-3h4l1 3',                               // note/clipboard
    6: 'M12 2a8 8 0 108 8 M12 6v6l4 2',                              // clock
    7: 'M4 4h7v7H4z M13 4h7v7h-7z M4 13h7v7H4z M13 13h7v7h-7z',      // grid/identity
    8: 'M8 12a4 4 0 100 8 4 4 0 000-8z M12 14l8-8 M14 6l4 4',        // key
    9: 'M12 2l9 5v10l-9 5-9-5V7z M12 12l9-5 M12 12L3 7 M12 12v10',   // cube
    10: 'M3 12h4l3-8 4 16 3-8h4',                                   // pulse/heartbeat
    11: 'M12 3l10 18H2z M12 10v5 M12 18v.5',                         // warning
    12: 'M3 6h18v12H3z M3 10h18',                                    // card
    13: 'M5 3l14 9-14 9z',                                           // play
    14: 'M4 4h16v13H4z M4 8h16 M8 21h8',                             // terminal
    15: 'M12 2a10 10 0 100 20 10 10 0 000-20z M8 12h8 M12 8v8',      // plus/cross
    16: 'M12 2a10 10 0 100 20 10 10 0 000-20z M8 12h8',              // minus
    17: 'M4 20V8l8-5 8 5v12 M9 20v-6h6v6',                           // home
    18: 'M3 12l9-9 9 9-9 9z',                                       // diamond
    19: 'M12 2a8 8 0 100 16 8 8 0 000-16z M5 22h14',                 // magnifier on line
    20: 'M6 4h12v16H6z M9 8h6 M9 12h6 M9 16h3',                      // doc/list
    21: 'M12 2l8 4v6c0 5-3.5 8.5-8 10-4.5-1.5-8-5-8-10V6z',          // shield
    22: 'M4 4h16v4H4z M4 10h16v4H4z M4 16h16v4H4z',                  // server/stack
    23: 'M3 5h18v14H3z M8 5v14',                                     // book
    24: 'M12 3l9 5v8l-9 5-9-5V8z M12 3v18',                          // box/3d
    25: 'M6 3h12l4 6-10 12L2 9z',                                    // gem
    26: 'M5 3h14v14H5z M9 21h6 M9 17v4h6v-4',                        // flag/banner
    27: 'M12 2l4 8 8 1-6 5.5L19.5 23 12 18.5 4.5 23 6 16.5 0 11l8-1z',// star filled alt
    28: 'M4 5h16v10H4z M12 15v5 M8 20h8',                            // screen stand
    29: 'M3 10h18 M12 3v18',                                         // crosshair
    30: 'M4 16c4 0 4-8 8-8s4 8 8 8',                                 // wave
    31: 'M8 3v18 M16 3v18 M8 8h8 M8 16h8',                           // network nodes
    32: 'M4 4h16v12H4z M10 16v5 M14 16v5 M7 21h10',                  // trash-ish bin stand
    33: 'M5 7h14v12H5z M9 7V4h6v3',                                  // floppy
    34: 'M3 7l9-4 9 4v10l-9 4-9-4z M3 7l9 4 9-4 M12 11v10',          // envelope 3d
    35: 'M12 2a10 10 0 100 20 10 10 0 000-20z M7 12h10 M12 7v10',    // settings plus
    36: 'M4 9h16v6H4z M6 15v6h12v-6',                                // plug/connector
    37: 'M12 4v16 M6 8l6-4 6 4 M6 8v8l6 4 6-4V8',                    // hourglass-ish
    38: 'M3 12h4l2-6 4 12 2-6h6',                                    // oscilloscope
    39: 'M5 5h14v14H5z M9 9h6v6H9z',                                 // inset square
    40: 'M12 2a8 8 0 100 16 8 8 0 000-16z M12 6v6l4 2 M2 22h20',     // clock w/ base
    41: 'M8 3h8l4 4v14H4V7z M8 3v4h8',                               // package
    42: 'M6 8h12v8H6z M12 16v5 M8 21h8',                             // sync box
    43: 'M5 6h14l-1 15H6z M9 6V3h6v3 M9 11v6 M12 11v6 M15 11v6',     // trash bin
    44: 'M4 18h16 M6 18V9h12v9 M12 3v6 M9 6l3 3 3-3',                // archive box in
    45: 'M12 2l9 6v14H3V8z M12 11a3 3 0 100 6 3 3 0 000-6z',         // vault/lock home
    46: 'M3 6h18v12H3z M12 6v12 M3 12h18',                           // window 4 panes
    47: 'M6 3h12v18H6z M9 7h6 M9 11h6 M9 15h6',                      // terminal list
    48: 'M4 4h16v16H4z M4 10h16 M10 10v10',                          // folder
    49: 'M4 4h7l2 3h7v13H4z',                                       // open folder
    50: 'M3 8l9-5 9 5-9 5z M3 8v8l9 5 9-5V8 M21 8l-9 5',             // layers
    51: 'M8 4h8v6H8z M10 10v4h4v-4 M7 14h10v6H7z',                   // network
    52: 'M12 2l10 8-4 12H6L2 10z M12 8v8',                           // badge/locked
    53: 'M5 5h14v14H5z M9 9l6 6 M15 9l-6 6',                         // red X box
    54: 'M5 5h14v14H5z M9 15l6-6 M9 9l6 6',                          // green check box
    55: 'M12 3l9 9-9 9-9-9z',                                       // rotated square
    56: 'M3 12h4l2-4 3 8 2-4h7',                                    // chart line
    57: 'M5 20V10 M10 20V4 M15 20V8 M20 20V12',                      // bar chart
    58: 'M4 4h16v12H4z M4 20h16',                                    // projector
    59: 'M8 2h8v20H8z M8 6h8 M8 18h8',                               // phone
    60: 'M4 6h16v12H4z M10 18l-2 3 M14 18l2 3',                      // laptop
    61: 'M5 8h14v8H5z M12 16v6 M7 22h10',                            // camera-ish stand
    62: 'M12 2a5 5 0 015 5v1h2v14H5V8h2a5 5 0 015-6z',               // shopping bag
    63: 'M6 4h12v16H6z M12 8v8 M8 12h8',                            // cassette/plus doc
    64: 'M4 4h16v16H4z M8 8h8v8H8z',                                 // nested squares
    65: 'M3 12a9 9 0 1018 0 9 9 0 00-18 0z M12 7v5l3 3',             // clock plain
    66: 'M12 2l3 7 7 .5-5.5 4.5L18.5 22 12 17.5 5.5 22l2-8L2 9.5 9 9z',// star alt
    67: 'M6 3h12v18H6z M9 8h6 M9 12h6 M9 16h6',                      // tablet list
  }

  // status colors like KeePassXC (warning yellow, error red, ok green)
  const colors: Record<number, string> = {
    11: '#f2c744', 43: '#8a8f98', 53: '#da4453', 54: '#27ae60',
  }
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke={colors[id] ?? 'currentColor'}
  stroke-width="1.7"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <path d={glyphs[id] ?? glyphs[0]} />
</svg>
