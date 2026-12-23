<script lang="ts">
  const pins = Array.from({ length: 22 }, (_, i) => i * 4.6);
</script>

<svg
  class="board"
  viewBox="0 0 620 420"
  role="img"
  aria-label="Exploded diagram of an edge AI board with processor, memory and connectors"
>
  <defs>
    <pattern id="dots" width="16" height="16" patternUnits="userSpaceOnUse">
      <circle cx="8" cy="8" r=".85" fill="currentColor" opacity=".32" />
    </pattern>
    <linearGradient id="silicon" x2="1" y2="1">
      <stop stop-color="#555" /><stop offset=".55" stop-color="#161616" /><stop
        offset="1"
        stop-color="#333"
      />
    </linearGradient>
    <linearGradient id="metal">
      <stop stop-color="#888" /><stop offset=".45" stop-color="#fff" /><stop
        offset="1"
        stop-color="#aaa"
      />
    </linearGradient>
    <filter id="shade" x="-30%" y="-40%" width="170%" height="190%">
      <feGaussianBlur stdDeviation="12" />
    </filter>
    <g id="socket" stroke="#161616" stroke-width="1.6" stroke-linejoin="round">
      <path fill="#999" d="M0 0v40l42 23V23Z" />
      <path fill="url(#metal)" d="M0 0l42 23 34-18-42-23Z" />
      <path fill="#ddd" d="M42 23v40l34-18V5Z" />
      {#each [0, 17] as y (y)}
        <g transform={"translate(0 " + y + ")"}>
          <path fill="#111" d="M47 26l24-13v10L47 36Z" /><path
            stroke="white"
            d="M50 29l18-10"
          />
        </g>
      {/each}
      <path d="M14 3l7 4m7 1 7 4M7 13l28 15M7 26l28 15" stroke="#444" />
    </g>
  </defs>
  <rect x="5" y="5" width="610" height="410" fill="url(#dots)" />
  <path
    d="M16 24h16m-8-8v16M576 24h16m-8-8v16M16 392h16m-8-8v16M576 392h16m-8-8v16"
    stroke="currentColor"
    stroke-width="1.5"
  />
  <g transform="matrix(.87 .47 -.87 .47 272 98)">
    <rect
      x="24"
      y="23"
      width="310"
      height="240"
      rx="12"
      filter="url(#shade)"
      fill="#111"
      opacity=".32"
    />
    {#each [12, 8, 4, 0] as d (d)}
      <rect
        x={d}
        y={d}
        width="310"
        height="240"
        rx="10"
        fill={d ? "#101010" : "#292929"}
        stroke="#aaa"
        stroke-width="1.4"
      />
    {/each}
    <g fill="none" stroke="#999" stroke-width=".9">
      {#each Array(12).keys() as i (i)}
        <path
          d={`M${16 + i * 3} 218v-${50 + i * 2}l32 -32V${49 + i * 3}h80 M${144 + i * 4} 118v${33 + i * 2}l37 37h${87 - i * 4} M${129 + i * 4} 114V${60 - i * 2}l20 -20h100`}
        />
        <circle cx={16 + i * 3} cy="218" r="1" />
      {/each}
    </g>
    {#each [[14, 14], [296, 14], [14, 226], [296, 226]] as p (p)}
      <circle
        cx={p[0]}
        cy={p[1]}
        r="7"
        fill="#151515"
        stroke="#ddd"
        stroke-width="4"
      />
    {/each}
    <rect
      x="77"
      y="61"
      width="118"
      height="108"
      fill="#111"
      stroke="white"
      stroke-width="2"
    />
    {#each pins as x (x)}
      {#each Array(19).keys() as i (i)}
        <circle cx={88 + x} cy={69 + i * 5} r="1.2" fill="#ccc" />
      {/each}
    {/each}
    {#each [0, 1] as n (n)}
      <g transform={"translate(205 " + (62 + 56 * n) + ")"}>
        {#each Array(11).keys() as i (i)}
          <path
            d={"M" + (3 + i * 3) + " -4v52"}
            stroke="#ddd"
            stroke-width="1.6"
          />
        {/each}
        <rect width="36" height="44" fill="black" stroke="#777" />
        <rect
          x="-4"
          y="-4"
          width="36"
          height="44"
          fill="url(#silicon)"
          stroke="#aaa"
        />
        <path d="M5 10h18m-18 4h11" stroke="#aaa" />
      </g>
    {/each}
    {#each [0, 1, 2, 3, 4, 5, 6] as n (n)}
      <g transform={"translate(" + (68 + n * 23) + " 197)"}>
        <rect width="15" height="11" fill="#bbb" stroke="#111" /><rect
          x="3"
          width="9"
          height="11"
          fill="#555"
        />
        <rect x="6" y="17" width="8" height="4" fill="#ddd" />
      </g>
    {/each}
    <rect x="25" y="37" width="18" height="148" fill="#080808" stroke="#aaa" />
    {#each pins as x (x)}
      {#each [29, 38] as z (z)}
        <path
          d={"M" + z + " " + (42 + x * 1.34) + "l-13 -13"}
          stroke="#111"
          stroke-width="4"
        />
        <path
          d={"M" + z + " " + (42 + x * 1.34) + "l-13 -13"}
          stroke="#eee"
          stroke-width="1.7"
        />
      {/each}
    {/each}
    <g fill="#ddd">
      {#each Array(18).keys() as i (i)}<rect
          x={75 + i * 9}
          y="18"
          width="5"
          height="10"
        />{/each}
    </g>
  </g>
  <use href="#socket" x="421" y="161" /><use href="#socket" x="376" y="186" />
  <g transform="translate(332 214)"><use href="#socket" /></g>
  <g transform="matrix(.87 .47 -.87 .47 272 98)">
    {#each [[77, 61], [195, 61], [77, 169], [195, 169]] as p (p)}
      <path
        d={"M" + p[0] + " " + p[1] + "l-88 -88"}
        stroke="currentColor"
        stroke-dasharray="4 5"
        stroke-width="1.3"
      />
    {/each}
    <g transform="translate(-11 -27)">
      {#each pins as x (x)}
        <path
          d={"M" + (9 + x) + " 104v18 M111 " + (5 + x * 0.94) + "h19"}
          stroke="#222"
          stroke-width="3"
        />
        <path
          d={"M" + (9 + x) + " 104v18 M111 " + (5 + x * 0.94) + "h19"}
          stroke="#ddd"
          stroke-width="1.5"
        />
      {/each}
      {#each [12, 9, 6, 3, 0] as d (d)}<rect
          x={d}
          y={d}
          width="118"
          height="108"
          rx="4"
          fill={d ? "#111" : "url(#silicon)"}
          stroke={d ? "#666" : "#ccc"}
          stroke-width="1.3"
        />{/each}
      <rect
        x="9"
        y="9"
        width="100"
        height="90"
        rx="2"
        fill="none"
        stroke="#aaa"
      />
      <circle cx="16" cy="16" r="2" fill="white" />
      <path
        d="M37 66l13-23h10L47 66Zm16 0 13-23h10L63 66Zm16 0 8-14 8 14Z"
        fill="#fff"
      />
    </g>
  </g>
  <g stroke="currentColor" fill="none">
    <path d="M218 88l-44-36H65M411 145l59-61h88M364 328l38 41h122" />
  </g>
  <g
    fill="currentColor"
    font-family="monospace"
    font-size="13"
    letter-spacing="1"
  >
    <text x="65" y="43">01 / AI CHIP</text><text x="463" y="75">
      02 / I/O
    </text><text x="410" y="360">03 / PCB</text>
  </g>
</svg>
