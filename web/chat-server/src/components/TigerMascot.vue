<script setup>
import { computed, shallowRef, useTemplateRef, watch } from "vue";
import { useViewportDrag } from "@/composables/useViewportDrag";

const props = defineProps({
  placement: {
    type: String,
    required: true,
    validator: (value) => value === "access" || value === "workspace",
  },
});

const paused = shallowRef(false);
const mascotUrl = `${process.env.BASE_URL}tiger-mascot.png`;
const stage = useTemplateRef("stage");
const { dragging, dragStyle, startDrag, moveDrag, endDrag, resetPosition } = useViewportDrag(stage);
const motionStopped = computed(() => paused.value || dragging.value);

watch(() => props.placement, resetPosition);
</script>

<template>
  <div
    ref="stage"
    class="mascot-stage"
    :class="[
      `mascot-stage--${props.placement}`,
      { 'mascot-stage--paused': motionStopped, 'mascot-stage--dragging': dragging },
    ]"
    :style="dragStyle"
  >
    <div class="mascot-yard" aria-hidden="true">
      <div class="mascot-trail"></div>
      <div class="mascot-track">
        <span class="mascot-shadow"></span>
        <img
          class="mascot-tiger"
          :src="mascotUrl"
          width="448"
          height="448"
          alt=""
          draggable="false"
          @pointerdown="startDrag"
          @pointermove="moveDrag"
          @pointerup="endDrag"
          @pointercancel="endDrag"
          @lostpointercapture="endDrag"
        />
        <span class="mascot-spark"></span>
      </div>
    </div>
    <button
      class="mascot-toggle"
      type="button"
      :aria-label="paused ? '播放吉祥物动画' : '暂停吉祥物动画'"
      :title="paused ? '播放动画' : '暂停动画'"
      @click="paused = !paused"
    >
      <svg viewBox="0 0 20 20" width="14" height="14" fill="none" aria-hidden="true">
        <path v-if="paused" d="M7 4.5 15 10l-8 5.5z" fill="currentColor" />
        <path v-else d="M7 5v10m6-10v10" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" />
      </svg>
    </button>
  </div>
</template>

<style scoped>
.mascot-stage {
  --tiger-size: clamp(124px, 10vw, 166px);
  --mascot-step: clamp(12px, 1.5vw, 24px);
  --mascot-hop: clamp(24px, 3.2vw, 48px);
  --mascot-cycle: 6.4s;
  position: fixed;
  z-index: 1;
  inset-inline-end: 0;
  inset-block-end: clamp(18px, 5vh, 58px);
  display: grid;
  justify-items: center;
  width: var(--talk-mascot-lane);
  pointer-events: none;
}

.mascot-stage--access {
  --talk-mascot-lane: clamp(186px, 16vw, 270px);
  --tiger-size: clamp(152px, 13.8vw, 218px);
  --mascot-step: clamp(18px, 2vw, 34px);
  inset-inline-end: max(18px, calc((50vw - 280px - var(--talk-mascot-lane)) / 2));
  inset-block-end: clamp(44px, 15vh, 160px);
}

.mascot-stage--workspace {
  --talk-mascot-lane: 125px;
  --tiger-size: 82px;
  --mascot-step: 11px;
  --mascot-hop: 15px;
  inset-inline-start: calc(var(--talk-nav-width) + var(--talk-list-width) - var(--talk-mascot-lane) - 12px);
  inset-inline-end: auto;
  inset-block-end: 12px;
}

:global(.talk-app:has(.workspace-manager)) .mascot-stage--workspace {
  inset-inline-start: auto;
  inset-inline-end: 18px;
}

.mascot-stage--workspace .mascot-toggle { width: 21px; height: 21px; }

.mascot-yard {
  position: relative;
  display: grid;
  justify-items: center;
  align-items: end;
  width: 100%;
  height: calc(var(--tiger-size) + var(--mascot-hop));
}

.mascot-trail {
  position: absolute;
  inset-inline: 9%;
  inset-block-end: 5%;
  height: 18%;
  border: 1px dashed rgba(73, 97, 85, .22);
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(243, 173, 139, .16), transparent 74%);
}

.mascot-track {
  position: relative;
  display: grid;
  place-items: end center;
  width: var(--tiger-size);
  height: var(--tiger-size);
  animation: mascot-roam var(--mascot-cycle) infinite;
}

.mascot-shadow {
  position: absolute;
  inset-block-end: 3.5%;
  width: 64%;
  height: 10%;
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(44, 54, 47, .28), transparent 69%);
  animation: mascot-shadow var(--mascot-cycle) infinite;
}

.mascot-tiger {
  position: relative;
  display: block;
  width: 100%;
  height: auto;
  user-select: none;
  pointer-events: auto;
  touch-action: none;
  cursor: grab;
  transform-origin: 50% 95%;
  animation: mascot-hop var(--mascot-cycle) infinite;
}

.mascot-spark {
  position: absolute;
  inset-inline-end: 9%;
  inset-block-start: 20%;
  width: 17px;
  height: 17px;
  background: #d98c58;
  clip-path: polygon(50% 0, 62% 39%, 100% 50%, 62% 61%, 50% 100%, 38% 61%, 0 50%, 38% 39%);
  opacity: 0;
  animation: mascot-spark var(--mascot-cycle) infinite;
}

.mascot-stage--dragging .mascot-tiger { cursor: grabbing; }

.mascot-toggle {
  display: grid;
  place-items: center;
  width: 25px;
  height: 25px;
  justify-self: end;
  margin-inline-end: 9%;
  border: 1px solid rgba(75, 91, 80, .15);
  border-radius: 50%;
  background: #fffdf5;
  color: var(--talk-ink);
  cursor: pointer;
  pointer-events: auto;
}
.mascot-toggle:hover { background: var(--talk-peach); }

.mascot-stage--paused .mascot-track,
.mascot-stage--paused .mascot-tiger,
.mascot-stage--paused .mascot-shadow,
.mascot-stage--paused .mascot-spark {
  animation-play-state: paused;
}

@keyframes mascot-roam {
  0%, 17%, 64%, 100% { transform: translateX(0); }
  29%, 35% { transform: translateX(calc(-1 * var(--mascot-step))); }
  48%, 54% { transform: translateX(var(--mascot-step)); }
}

@keyframes mascot-hop {
  0%, 9%, 68%, 75%, 100% { transform: translateY(0) rotate(0) scale(1); }
  17%, 36%, 55% { transform: translateY(1px) rotate(0) scale(1.07, .93); }
  22% { transform: translateY(calc(-.7 * var(--mascot-hop))) rotate(-9deg) scale(.96, 1.05); animation-timing-function: ease-in; }
  29%, 48%, 64% { transform: translateY(2px) rotate(0) scale(1.1, .9); }
  42% { transform: translateY(calc(-1 * var(--mascot-hop))) rotate(9deg) scale(.95, 1.05); animation-timing-function: ease-in; }
  59% { transform: translateY(calc(-.65 * var(--mascot-hop))) rotate(-5deg) scale(.98, 1.04); animation-timing-function: ease-in; }
  82% { transform: translateY(-2px) rotate(3deg) scale(1, 1.02); }
  92% { transform: translateY(0) rotate(-2deg) scale(1); }
}

@keyframes mascot-shadow {
  0%, 17%, 29%, 36%, 48%, 55%, 64%, 100% { transform: scale(1); opacity: 1; }
  22%, 42%, 59% { transform: scale(.69); opacity: .54; }
}

@keyframes mascot-spark {
  0%, 34%, 57%, 100% { transform: translateY(0) scale(.5); opacity: 0; }
  42% { transform: translate(12px, -24px) scale(1); opacity: .8; }
  53% { transform: translate(19px, -36px) scale(.75); opacity: .14; }
}

@media (max-width: 1099px) {
  .mascot-stage--workspace { display: none; }
}

@media (max-width: 1019px) {
  .mascot-stage--access { display: none; }
}

@media (prefers-reduced-motion: reduce) {
  .mascot-track, .mascot-tiger, .mascot-shadow, .mascot-spark { animation: none; }
  .mascot-toggle { display: none; }
}
</style>
