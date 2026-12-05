<script setup lang="ts">
  // Drawing of the house front (TASKS H4), traced from the listing photos and laid out
  // on a grid so the parts line up:
  // - one center line (x = 200) for the walls, roof, dormer and spire;
  // - a left column (x = 136): the bay, the front window and its two lanterns;
  // - a right column (x = 279): the arched windows, the door, its lantern, the steps and rails;
  // - one line for every stone cap.
  // Colors come from the theme's --x-* variables (x-theme-gibson.css), falling back to the theme's
  // regular tokens, so the drawing recolors under any theme. Under Gibson Night the windows glow.
  withDefaults(defineProps<{ label?: string }>(), { label: "House front" });

  const L = 136; // left column: bay, front window, lanterns
  const R = 279; // right column: arched windows, door, steps
  const CAP = 342; // top of the knee-wall caps

  const piers = [
    { x: 44, w: 24 },
    { x: 200, w: 22 },
    { x: 332, w: 24 },
  ];
  const lanterns = [L - 26, L + 26, R];
  const arches = [R - 38, R + 4];
  const upperSteps = Array.from({ length: 8 }, (_, i) => ({ y: 380 + i * 6, x: R - 38, w: 76 }));
  const lowerSteps = Array.from({ length: 7 }, (_, i) => ({ y: 428 + i * 10.5, x: R - 43, w: 86 }));
  const shrubs = [
    { cx: 36, cy: 404, rx: 20, ry: 16 },
    { cx: L - 40, cy: 414, rx: 16, ry: 9 },
    { cx: L, cy: 414, rx: 16, ry: 9 },
    { cx: L + 40, cy: 414, rx: 16, ry: 9 },
    { cx: 364, cy: 404, rx: 20, ry: 16 },
  ];
  const wallRows = [
    { y: 435, xs: [56, 112, 168, 224, 356] },
    { y: 456.5, xs: [28, 84, 140, 196, 340, 384] },
    { y: 478, xs: [56, 112, 168, 224, 356] },
  ];
  const bell = (x: number, y: number) =>
    `M${x - 2.5},${y + 3} C${x - 9},${y + 6} ${x - 9},${y + 15} ${x - 6},${y + 17} ` +
    `H${x + 6} C${x + 9},${y + 15} ${x + 9},${y + 6} ${x + 2.5},${y + 3} Z`;
</script>

<template>
  <!-- The drawing is styled by its scoped classes below, not by Tailwind utilities. -->
  <!-- eslint-disable tailwindcss/no-custom-classname -->
  <svg viewBox="0 0 400 520" role="img" :aria-label="label" class="x-facade block h-auto w-full">
    <!-- sky and sidewalk -->
    <rect class="sky" width="400" height="520" />
    <rect class="ground" y="500" width="400" height="20" />

    <!-- chimney -->
    <rect class="brick-dark" x="82" y="28" width="20" height="62" />
    <rect class="stone" x="79" y="24" width="26" height="5" />

    <!-- low hipped roof, symmetric about the center line -->
    <polygon class="slate" points="40,104 120,79 280,79 360,104" />
    <line class="slate-line" x1="80" y1="92" x2="320" y2="92" />

    <!-- dormer: shingled box with flared eaves; a steep spire over the arched middle window -->
    <rect class="slate" x="126" y="56" width="148" height="50" />
    <g class="slate-line">
      <line x1="126" y1="68" x2="274" y2="68" />
      <line x1="126" y1="80" x2="274" y2="80" />
      <line x1="126" y1="92" x2="274" y2="92" />
    </g>
    <polygon class="trim" points="116,57 126,51 274,51 284,57 274,59 126,59" />
    <polygon class="slate" points="167,58 200,4 233,58" />
    <polygon class="trim" points="163,59 200,2 237,59 231,59 200,10 169,59" />
    <rect class="trim" x="198" y="0" width="4" height="6" />
    <rect class="trim" x="141" y="69" width="29" height="37" />
    <rect class="glass" x="144" y="72" width="23" height="31" />
    <rect class="trim" x="230" y="69" width="29" height="37" />
    <rect class="glass" x="233" y="72" width="23" height="31" />
    <path class="trim" d="M180.5,106 V64 A19.5 19.5 0 0 1 219.5,64 V106 Z" />
    <path class="glass" d="M184.5,103 V64 A15.5 15.5 0 0 1 215.5,64 V103 Z" />
    <line class="trim-line" x1="184.5" y1="78" x2="215.5" y2="78" />

    <!-- deep cornice over a dark frieze -->
    <rect class="trim" x="38" y="101" width="324" height="11" />
    <rect class="slate" x="44" y="112" width="312" height="24" />
    <rect class="trim" x="44" y="136" width="312" height="4" />

    <!-- upper wall, downspouts at the corners -->
    <rect class="brick" x="44" y="140" width="312" height="81" />
    <rect class="trim" x="47" y="140" width="3" height="81" />
    <rect class="trim" x="350" y="140" width="3" height="81" />

    <!-- angled bay on the left column -->
    <polygon class="trim" :points="`${L - 60},133 ${L - 31},119 ${L + 31},119 ${L + 60},133`" />
    <polygon class="trim" :points="`${L - 56},133 ${L - 30},128 ${L - 30},212 ${L - 56},207`" />
    <polygon class="glass" :points="`${L - 51},137 ${L - 35},134 ${L - 35},207 ${L - 51},204`" />
    <rect class="trim" :x="L - 30" y="128" width="60" height="84" />
    <rect class="glass" :x="L - 25" y="134" width="50" height="73" />
    <line class="trim-line" :x1="L" y1="134" :x2="L" y2="207" />
    <polygon class="trim" :points="`${L + 30},128 ${L + 56},133 ${L + 56},207 ${L + 30},212`" />
    <polygon class="glass" :points="`${L + 35},134 ${L + 51},137 ${L + 51},204 ${L + 35},207`" />
    <polygon
      class="slate"
      :points="`${L - 56},207 ${L - 30},212 ${L + 30},212 ${L + 56},207 ${L + 49},221 ${L - 49},221`"
    />

    <!-- two round-arched windows on the right column -->
    <g v-for="x in arches" :key="x">
      <path class="trim" :d="`M${x},217 V169 A17 17 0 0 1 ${x + 34},169 V217 Z`" />
      <path class="glass" :d="`M${x + 4},213 V169 A13 13 0 0 1 ${x + 30},169 V213 Z`" />
      <line class="trim-line" :x1="x + 4" y1="184" :x2="x + 30" y2="184" />
      <rect class="trim" :x="x - 3" y="215" width="40" height="4" />
    </g>

    <!-- porch roof: white fascia, dark beam, light soffit -->
    <rect class="trim" x="36" y="220" width="328" height="12" />
    <rect class="slate" x="40" y="232" width="320" height="22" />
    <rect class="trim" x="44" y="254" width="312" height="6" />

    <!-- porch wall, in shade -->
    <rect class="brick" x="44" y="260" width="312" height="145" />
    <rect class="shade" x="44" y="260" width="312" height="82" />

    <!-- front window on the left column -->
    <rect class="trim" :x="L - 32" y="288" width="64" height="54" />
    <rect class="glass" :x="L - 27" y="293" width="54" height="44" />
    <line class="trim-line" :x1="L - 27" y1="305" :x2="L + 27" y2="305" />

    <!-- house number and mailbox between the middle pier and the door -->
    <ellipse class="iron" cx="230" cy="306" rx="5" ry="3" />
    <rect class="iron" x="225" y="316" width="10" height="7" rx="1" />

    <!-- door with full-width transom and sidelights, on the right column -->
    <rect class="trim" :x="R - 41" y="284" width="82" height="96" />
    <rect class="glass" :x="R - 37" y="288" width="74" height="11" />
    <rect class="glass" :x="R - 37" y="304" width="12" height="74" />
    <rect class="glass" :x="R + 25" y="304" width="12" height="74" />
    <rect class="wood" :x="R - 19" y="303" width="38" height="77" />
    <rect class="glass" :x="R - 14" y="308" width="28" height="42" />
    <rect class="panel" :x="R - 14" y="356" width="28" height="18" />

    <!-- knee walls, all capped on one line -->
    <rect class="brick" x="68" :y="CAP" width="132" height="63" />
    <rect class="stone" x="66" :y="CAP" width="136" height="6" />
    <rect class="brick" x="222" :y="CAP" width="16" height="63" />
    <rect class="stone" x="220" :y="CAP" width="20" height="6" />
    <rect class="brick" x="320" :y="CAP" width="12" height="63" />
    <rect class="stone" x="318" :y="CAP" width="16" height="6" />

    <!-- full-height brick piers with caps at the top and on the knee-wall line -->
    <g v-for="p in piers" :key="p.x">
      <rect class="brick" :x="p.x" y="258" :width="p.w" height="147" />
      <rect class="stone" :x="p.x - 2" y="252" :width="p.w + 4" height="8" />
      <rect class="stone" :x="p.x - 2" :y="CAP - 8" :width="p.w + 4" height="8" />
    </g>

    <!-- pendant lanterns: two over the front window, one at the door -->
    <g v-for="x in lanterns" :key="x">
      <circle class="halo" :cx="x" cy="272" r="12" />
      <line class="iron-line" :x1="x" y1="260" :x2="x" y2="262" />
      <rect class="iron" :x="x - 2.5" y="262" width="5" height="3" />
      <path class="glow" :d="bell(x, 262)" />
      <circle class="iron" :cx="x" cy="281" r="1.5" />
    </g>

    <!-- garden bed -->
    <rect class="soil" x="20" y="405" :width="R - 43 - 20" height="30" />
    <rect class="soil" :x="R + 43" y="405" :width="400 - R - 43" height="30" />
    <g class="leaf">
      <ellipse v-for="s in shrubs" :key="s.cx" :cx="s.cx" :cy="s.cy" :rx="s.rx" :ry="s.ry" />
    </g>

    <!-- stone retaining wall on both sides of the lower steps -->
    <rect class="stone" x="20" y="435" :width="R - 43 - 20" height="65" />
    <rect class="stone" :x="R + 43" y="435" :width="400 - R - 43" height="65" />
    <g class="mortar-line">
      <line x1="20" y1="456.5" :x2="R - 43" y2="456.5" />
      <line x1="20" y1="478" :x2="R - 43" y2="478" />
      <line :x1="R + 43" y1="456.5" x2="400" y2="456.5" />
      <line :x1="R + 43" y1="478" x2="400" y2="478" />
      <template v-for="row in wallRows" :key="row.y">
        <line v-for="x in row.xs" :key="`${row.y}-${x}`" :x1="x" :y1="row.y" :x2="x" :y2="row.y + 21.5" />
      </template>
    </g>

    <!-- steps: an upper flight as wide as the door frame, a wider lower flight through the wall -->
    <rect v-for="s in upperSteps" :key="`u${s.y}`" class="step" :x="s.x" :y="s.y" :width="s.w" height="6" />
    <rect v-for="s in lowerSteps" :key="`l${s.y}`" class="step" :x="s.x" :y="s.y" :width="s.w" height="10.5" />

    <!-- iron rails following the step edges -->
    <g class="iron-line">
      <polyline :points="`${R - 36},368 ${R - 36},428 ${R - 41},436 ${R - 41},500`" />
      <polyline :points="`${R + 36},368 ${R + 36},428 ${R + 41},436 ${R + 41},500`" />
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
  .panel {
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
  .slate-line,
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
