<script setup lang="ts">
  // Drawing of the house front (TASKS H4), traced from the listing photos: a slate
  // dormer with flared eaves and a steep spire over an arched window, low hipped roof and chimney,
  // a deep white cornice over a dark frieze, an angled bay and two arched windows, a porch with a
  // heavy two-band roof, full-height brick piers with stone caps, knee walls, three pendant lanterns,
  // a door with transom and sidelights, and two flights of steps with iron rails past a garden bed
  // and a stone retaining wall.
  // Colors come from the theme's --x-* variables (x-theme-gibson.css), falling back to the theme's
  // regular tokens, so the drawing recolors under any theme. Under Gibson Night the windows glow.
  withDefaults(defineProps<{ label?: string }>(), { label: "House front" });

  const upperSteps = Array.from({ length: 8 }, (_, i) => ({ y: 380 + i * 6, x: 238 - i * 0.5, w: 80 + i }));
  const lowerSteps = Array.from({ length: 7 }, (_, i) => ({ y: 428 + i * 10.5, x: 239, w: 94 }));
  const wallBlocks = [
    { y: 435, xs: [46, 92, 138, 184, 230] },
    { y: 456.5, xs: [23, 69, 115, 161, 207] },
    { y: 478, xs: [46, 92, 138, 184, 230] },
  ];
</script>

<template>
  <!-- The drawing is styled by its scoped classes below, not by Tailwind utilities. -->
  <!-- eslint-disable tailwindcss/no-custom-classname -->
  <svg viewBox="0 0 400 520" role="img" :aria-label="label" class="x-facade block h-auto w-full">
    <!-- sky and sidewalk -->
    <rect class="sky" width="400" height="520" />
    <rect class="ground" y="500" width="400" height="20" />

    <!-- chimney -->
    <rect class="brick-dark" x="86" y="27" width="19" height="62" />
    <rect class="stone" x="83" y="23" width="25" height="5" />

    <!-- low hipped roof behind the dormer -->
    <polygon class="slate" points="38,104 118,79 290,79 342,104" />
    <g class="slate-line">
      <line x1="80" y1="92" x2="316" y2="92" />
    </g>

    <!-- dormer: shingled box with flared eaves and a steep spire over the arched middle window -->
    <rect class="slate" x="128" y="56" width="147" height="50" />
    <g class="slate-line">
      <line x1="128" y1="68" x2="275" y2="68" />
      <line x1="128" y1="80" x2="275" y2="80" />
      <line x1="128" y1="92" x2="275" y2="92" />
    </g>
    <polygon class="trim" points="118,57 128,51 275,51 285,57 275,59 128,59" />
    <polygon class="slate" points="170,58 202.5,4 235,58" />
    <polygon class="trim" points="166,59 202.5,2 239,59 233,59 202.5,10 172,59" />
    <rect class="trim" x="200.5" y="0" width="4" height="6" />
    <!-- side windows -->
    <rect class="trim" x="144" y="69" width="29" height="37" />
    <rect class="glass" x="147" y="72" width="23" height="31" />
    <rect class="trim" x="230" y="69" width="29" height="37" />
    <rect class="glass" x="233" y="72" width="23" height="31" />
    <!-- arched middle window -->
    <path class="trim" d="M183,106 V64 A19.5 19.5 0 0 1 222,64 V106 Z" />
    <path class="glass" d="M187,103 V64 A15.5 15.5 0 0 1 218,64 V103 Z" />
    <line class="trim-line" x1="187" y1="78" x2="218" y2="78" />

    <!-- deep cornice over a dark frieze -->
    <rect class="trim" x="36" y="101" width="306" height="11" />
    <rect class="slate" x="42" y="112" width="294" height="24" />
    <rect class="trim" x="42" y="136" width="294" height="4" />

    <!-- upper wall, downspouts -->
    <rect class="brick" x="42" y="140" width="294" height="81" />
    <rect class="trim" x="69" y="140" width="3" height="81" />
    <rect class="trim" x="330" y="140" width="3" height="81" />

    <!-- angled bay: narrow sides, wide center, cap rising into the frieze, slate panel below -->
    <polygon class="trim" points="96,133 126,119 177,119 207,133" />
    <polygon class="trim" points="100,133 127,128 127,212 100,207" />
    <polygon class="glass" points="105,137 122,134 122,207 105,204" />
    <rect class="trim" x="127" y="128" width="49" height="84" />
    <rect class="glass" x="132" y="134" width="39" height="73" />
    <polygon class="trim" points="176,128 203,133 203,207 176,212" />
    <polygon class="glass" points="181,134 198,137 198,204 181,207" />
    <polygon class="slate" points="100,207 127,212 176,212 203,207 196,221 107,221" />

    <!-- two round-arched windows -->
    <g v-for="x in [240, 283]" :key="x">
      <path class="trim" :d="`M${x},216 V176 A16 16 0 0 1 ${x + 32},176 V216 Z`" />
      <path class="glass" :d="`M${x + 3.5},213 V176 A12.5 12.5 0 0 1 ${x + 28.5},176 V213 Z`" />
      <rect class="trim" :x="x - 3" y="215" width="38" height="4" />
    </g>

    <!-- porch roof: white fascia, dark beam, light soffit -->
    <rect class="trim" x="34" y="220" width="324" height="12" />
    <rect class="slate" x="38" y="232" width="316" height="22" />
    <rect class="trim" x="44" y="254" width="306" height="6" />

    <!-- porch wall, in shade -->
    <rect class="brick" x="44" y="260" width="306" height="145" />
    <rect class="shade" x="44" y="260" width="306" height="82" />

    <!-- front window -->
    <rect class="trim" x="125" y="279" width="61" height="63" />
    <rect class="glass" x="130" y="284" width="51" height="53" />

    <!-- address plate and mailbox -->
    <ellipse class="iron" cx="227" cy="309" rx="6" ry="3.5" />
    <rect class="iron" x="221" y="321" width="12" height="7" rx="1" />

    <!-- door with full-width transom and sidelights -->
    <rect class="trim" x="237" y="275" width="81" height="105" />
    <rect class="glass" x="241" y="279" width="73" height="13" />
    <rect class="glass" x="241" y="298" width="12" height="80" />
    <rect class="glass" x="302" y="298" width="12" height="80" />
    <rect class="wood" x="258" y="296" width="38" height="84" />
    <rect class="glass" x="263" y="301" width="28" height="47" />
    <rect class="wood-line" x="263" y="354" width="28" height="20" />

    <!-- knee walls with stone caps -->
    <rect class="brick" x="67" y="342" width="125" height="63" />
    <rect class="stone" x="65" y="342" width="129" height="6" />
    <rect class="brick" x="211" y="344" width="26" height="61" />
    <rect class="stone" x="209" y="344" width="30" height="6" />
    <rect class="brick" x="318" y="345" width="13" height="60" />
    <rect class="stone" x="316" y="345" width="17" height="6" />

    <!-- full-height brick piers with stone caps -->
    <g
      v-for="p in [
        { x: 45, w: 23 },
        { x: 191, w: 20 },
        { x: 331, w: 24 },
      ]"
      :key="p.x"
    >
      <rect class="brick" :x="p.x" y="258" :width="p.w" height="147" />
      <rect class="stone" :x="p.x - 2" y="252" :width="p.w + 4" height="8" />
      <rect class="stone" :x="p.x - 2" y="330" :width="p.w + 4" height="8" />
    </g>

    <!-- three pendant lanterns -->
    <g
      v-for="l in [
        { x: 108, y: 268 },
        { x: 150, y: 268 },
        { x: 277, y: 280 },
      ]"
      :key="l.x"
    >
      <circle class="halo" :cx="l.x" :cy="l.y + 8" r="13" />
      <line class="iron-line" :x1="l.x" y1="260" :x2="l.x" :y2="l.y" />
      <rect class="iron" :x="l.x - 2.5" :y="l.y" width="5" height="3" />
      <path
        class="glow"
        :d="`M${l.x - 2.5},${l.y + 3} C${l.x - 9},${l.y + 6} ${l.x - 9},${l.y + 15} ${l.x - 6},${l.y + 17} H${l.x + 6} C${l.x + 9},${l.y + 15} ${l.x + 9},${l.y + 6} ${l.x + 2.5},${l.y + 3} Z`"
      />
      <circle class="iron" :cx="l.x" :cy="l.y + 19" r="1.5" />
    </g>

    <!-- garden bed with shrubs -->
    <rect class="soil" x="20" y="405" width="219" height="30" />
    <rect class="soil" x="336" y="405" width="64" height="30" />
    <g class="leaf">
      <ellipse cx="38" cy="400" rx="20" ry="18" />
      <ellipse cx="70" cy="410" rx="18" ry="12" />
      <ellipse cx="128" cy="413" rx="16" ry="9" />
      <ellipse cx="170" cy="414" rx="20" ry="9" />
      <ellipse cx="224" cy="415" rx="15" ry="8" />
      <ellipse cx="380" cy="410" rx="20" ry="14" />
    </g>

    <!-- stone retaining wall -->
    <rect class="stone" x="20" y="435" width="219" height="65" />
    <rect class="stone" x="336" y="435" width="64" height="65" />
    <g class="mortar-line">
      <line x1="20" y1="456.5" x2="239" y2="456.5" />
      <line x1="20" y1="478" x2="239" y2="478" />
      <line x1="336" y1="456.5" x2="400" y2="456.5" />
      <line x1="336" y1="478" x2="400" y2="478" />
      <line x1="370" y1="435" x2="370" y2="456.5" />
      <line x1="356" y1="456.5" x2="356" y2="478" />
      <line x1="384" y1="456.5" x2="384" y2="478" />
      <line x1="370" y1="478" x2="370" y2="500" />
      <template v-for="row in wallBlocks" :key="row.y">
        <line v-for="x in row.xs" :key="`${row.y}-${x}`" :x1="x" :y1="row.y" :x2="x" :y2="row.y + 21.5" />
      </template>
    </g>

    <!-- steps: upper flight from the door, a wider lower flight through the wall -->
    <rect v-for="s in upperSteps" :key="`u${s.y}`" class="step" :x="s.x" :y="s.y" :width="s.w" height="6" />
    <rect v-for="s in lowerSteps" :key="`l${s.y}`" class="step" :x="s.x" :y="s.y" :width="s.w" height="10.5" />

    <!-- iron rails -->
    <g class="iron-line">
      <polyline points="243,338 243,382 243,428 243,500" />
      <polyline points="331,374 331,392 333,436 334,500" />
      <line x1="243" y1="404" x2="243" y2="430" />
      <line x1="333.5" y1="460" x2="333.5" y2="500" />
    </g>
  </svg>
</template>

<style scoped>
  .x-facade {
    --o: hsl(var(--x-iron, var(--foreground)) / 0.55);
  }
  .x-facade :is(rect, polygon, path, circle, ellipse):not(.sky, .ground, .halo, .shade, .soil, .leaf *) {
    stroke: var(--o);
    stroke-width: 0.8;
    stroke-linejoin: round;
  }
  .sky {
    fill: hsl(var(--x-sky, var(--muted)));
  }
  .ground {
    fill: hsl(var(--x-stone, var(--muted)) / 0.6);
  }
  .brick {
    fill: hsl(var(--x-brick, var(--primary)));
  }
  .brick-dark {
    fill: hsl(var(--x-brick-dark, var(--primary)));
  }
  .slate {
    fill: hsl(var(--x-slate, var(--secondary)));
  }
  .trim {
    fill: hsl(var(--x-trim, var(--card)));
  }
  .stone,
  .step {
    fill: hsl(var(--x-stone, var(--muted)));
  }
  .wood {
    fill: hsl(var(--x-wood, var(--secondary)));
  }
  .wood-line {
    fill: none;
  }
  .glass {
    fill: hsl(var(--x-glass, var(--accent)));
  }
  .glow {
    fill: hsl(var(--x-glow, var(--accent)));
  }
  .halo {
    fill: hsl(var(--x-glow, var(--accent)) / 0.22);
  }
  .shade {
    fill: hsl(0 0% 0% / 0.16);
  }
  .iron {
    fill: hsl(var(--x-iron, var(--foreground)));
  }
  .soil {
    fill: hsl(var(--x-iron, var(--foreground)) / 0.55);
  }
  .leaf ellipse {
    fill: hsl(var(--x-leaf, var(--secondary)));
  }
  .slate-line line,
  .mortar-line line {
    stroke: hsl(var(--x-iron, var(--foreground)) / 0.25);
    stroke-width: 0.8;
  }
  .trim-line {
    stroke: hsl(var(--x-trim, var(--card)));
    stroke-width: 1.5;
  }
  .iron-line,
  .iron-line :is(line, polyline) {
    stroke: hsl(var(--x-iron, var(--foreground)));
    stroke-width: 2;
    fill: none;
  }
</style>
