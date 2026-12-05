<script setup lang="ts">
  // Line drawing of the house front (TASKS H4): slate mansard with a gabled dormer,
  // an angled bay and two round-arched windows upstairs, a porch on brick piers with limestone caps,
  // gaslight lanterns, a stained door with sidelights, stone steps with iron rails.
  // Colors come from the theme's --x-* variables (x-theme-gibson.css), falling back to the theme's
  // regular tokens, so the drawing recolors under any theme. Under Gibson Night the windows glow.
  withDefaults(defineProps<{ label?: string }>(), { label: "House front" });
</script>

<template>
  <!-- The drawing is styled by its scoped classes below, not by Tailwind utilities. -->
  <!-- eslint-disable tailwindcss/no-custom-classname -->
  <svg viewBox="0 0 400 360" role="img" :aria-label="label" class="x-facade block h-auto w-full">
    <!-- sky and ground -->
    <rect class="sky" width="400" height="360" />
    <rect class="ground" y="344" width="400" height="16" />

    <!-- chimney -->
    <rect class="brick-dark" x="92" y="36" width="16" height="44" />
    <rect class="stone" x="89" y="32" width="22" height="6" />

    <!-- mansard roof and cornice -->
    <polygon class="slate" points="78,118 98,70 302,70 322,118" />
    <g class="slate-line">
      <line x1="90" y1="86" x2="310" y2="86" />
      <line x1="84" y1="102" x2="316" y2="102" />
    </g>
    <rect class="trim" x="70" y="114" width="260" height="9" />

    <!-- dormer: gable over three small windows, with a round light in the peak -->
    <rect class="slate" x="140" y="44" width="120" height="70" />
    <rect class="trim" x="140" y="44" width="5" height="70" />
    <rect class="trim" x="255" y="44" width="5" height="70" />
    <polygon class="slate" points="130,48 200,4 270,48" />
    <polygon class="trim" points="126,50 200,4 274,50 268,50 200,11 132,50" />
    <circle class="trim" cx="200" cy="30" r="9" />
    <circle class="glass" cx="200" cy="30" r="6" />
    <rect class="trim" x="152" y="54" width="28" height="46" />
    <rect class="glass" x="155" y="57" width="22" height="40" />
    <rect class="trim" x="186" y="54" width="28" height="46" />
    <rect class="glass" x="189" y="57" width="22" height="40" />
    <rect class="trim" x="220" y="54" width="28" height="46" />
    <rect class="glass" x="223" y="57" width="22" height="40" />
    <rect class="stone" x="148" y="100" width="104" height="5" />

    <!-- upper wall -->
    <rect class="brick" x="78" y="123" width="244" height="88" />

    <!-- angled bay window -->
    <polygon class="trim" points="96,134 118,125 174,125 196,134" />
    <polygon class="trim" points="100,134 118,130 118,190 100,186" />
    <polygon class="glass" points="104,138 115,135.5 115,184 104,182" />
    <rect class="trim" x="118" y="130" width="56" height="60" />
    <rect class="glass" x="123" y="135" width="46" height="50" />
    <line class="trim-line" x1="146" y1="135" x2="146" y2="185" />
    <polygon class="trim" points="174,130 192,134 192,186 174,190" />
    <polygon class="glass" points="177,135.5 188,138 188,182 177,184" />
    <polygon class="slate" points="100,186 118,190 174,190 192,186 186,202 106,202" />

    <!-- two round-arched windows, with brick arches and stone sills -->
    <g v-for="x in [222, 264]" :key="x">
      <path class="brick-dark" :d="`M${x - 4},194 V150 A17 17 0 0 1 ${x + 30},150 V194 Z`" />
      <path class="trim" :d="`M${x},192 V150 A13 13 0 0 1 ${x + 26},150 V192 Z`" />
      <path class="glass" :d="`M${x + 3},189 V150 A10 10 0 0 1 ${x + 23},150 V189 Z`" />
      <line class="trim-line" :x1="x + 3" y1="164" :x2="x + 23" y2="164" />
      <rect class="stone" :x="x - 5" y="192" width="36" height="4" />
    </g>

    <!-- porch roof: white fascia over a shadowed soffit -->
    <rect class="trim" x="68" y="210" width="264" height="11" />
    <rect class="slate" x="74" y="221" width="252" height="4" />

    <!-- porch wall in shade -->
    <rect class="brick" x="78" y="225" width="244" height="64" />
    <rect class="shade" x="78" y="225" width="244" height="64" />

    <!-- front window -->
    <rect class="trim" x="124" y="234" width="56" height="42" />
    <rect class="glass" x="129" y="239" width="46" height="32" />
    <rect class="stone" x="121" y="276" width="62" height="4" />

    <!-- door with transom and sidelights -->
    <rect class="trim" x="254" y="228" width="46" height="61" />
    <rect class="glass" x="257" y="231" width="40" height="7" />
    <rect class="glass" x="257" y="241" width="6" height="46" />
    <rect class="glass" x="291" y="241" width="6" height="46" />
    <rect class="wood" x="266" y="241" width="22" height="48" />
    <rect class="glass" x="270" y="246" width="14" height="18" />

    <!-- brick piers with limestone caps and bands -->
    <g v-for="x in [78, 232, 304]" :key="x">
      <rect class="brick" :x="x" y="225" width="18" height="64" />
      <rect class="stone" :x="x - 2" y="225" width="22" height="6" />
      <rect class="stone" :x="x - 2" y="262" width="22" height="4" />
    </g>

    <!-- gaslight lanterns hanging from the soffit -->
    <g v-for="x in [150, 214]" :key="x">
      <circle class="halo" :cx="x" cy="236" r="11" />
      <line class="iron-line" :x1="x" y1="225" :x2="x" y2="230" />
      <rect class="glow" :x="x - 5" y="230" width="10" height="12" rx="3" />
    </g>

    <!-- porch deck, brick skirt, stone retaining wall -->
    <rect class="stone" x="68" y="289" width="264" height="6" />
    <rect class="brick" x="78" y="295" width="244" height="22" />
    <rect class="stone" x="40" y="317" width="320" height="27" />
    <g class="mortar-line">
      <line x1="40" y1="330.5" x2="360" y2="330.5" />
      <line v-for="x in [72, 120, 168, 216, 312]" :key="`a${x}`" :x1="x" y1="317" :x2="x" y2="330.5" />
      <line v-for="x in [96, 144, 192, 288, 336]" :key="`b${x}`" :x1="x" y1="330.5" :x2="x" y2="344" />
    </g>

    <!-- steps with iron rails -->
    <rect
      v-for="(w, i) in [44, 48, 52, 56, 60, 64, 68, 72]"
      :key="i"
      class="step"
      :x="277 - w / 2"
      :y="295 + i * 6.125"
      :width="w"
      height="6.125"
    />
    <g class="iron-line">
      <polyline points="252,282 252,292 241,344" />
      <polyline points="302,282 302,292 313,344" />
      <line x1="246.5" y1="318" x2="246.5" y2="344" />
      <line x1="307.5" y1="318" x2="307.5" y2="344" />
    </g>
  </svg>
</template>

<style scoped>
  .x-facade {
    --o: hsl(var(--x-iron, var(--foreground)) / 0.55);
  }
  .x-facade :is(rect, polygon, path, circle):not(.sky, .ground, .halo, .shade) {
    stroke: var(--o);
    stroke-width: 0.8;
    stroke-linejoin: round;
  }
  .sky {
    fill: hsl(var(--x-sky, var(--muted)));
  }
  .ground {
    fill: hsl(var(--x-stone, var(--muted)) / 0.5);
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
    fill: hsl(0 0% 0% / 0.18);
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
