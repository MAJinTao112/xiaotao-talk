import { computed, onMounted, onUnmounted, shallowRef } from "vue";

const origin = { x: 0, y: 0 };
const clamp = (value, min, max) => Math.max(min, Math.min(value, max));

export function useViewportDrag(target) {
  const offset = shallowRef(origin);
  const active = shallowRef(null);
  const dragging = computed(() => active.value !== null);
  const dragStyle = computed(() => ({
    transform: `translate(${offset.value.x}px, ${offset.value.y}px)`,
  }));

  function getLimits() {
    const bounds = target.value?.getBoundingClientRect();
    if (!bounds?.width || !bounds.height) return null;
    const { x, y } = offset.value;
    const { clientWidth, clientHeight } = document.documentElement;
    return {
      minX: x - bounds.left,
      maxX: x + clientWidth - bounds.right,
      minY: y - bounds.top,
      maxY: y + clientHeight - bounds.bottom,
    };
  }

  function setOffset(next, limits) {
    offset.value = {
      x: clamp(next.x, limits.minX, limits.maxX),
      y: clamp(next.y, limits.minY, limits.maxY),
    };
  }

  function startDrag(event) {
    if (event.button !== 0 || !event.isPrimary || active.value) return;
    const limits = getLimits();
    if (!limits) return;

    const handle = event.currentTarget;
    handle.setPointerCapture(event.pointerId);
    event.preventDefault();
    active.value = {
      handle,
      pointerId: event.pointerId,
      startX: event.clientX - offset.value.x,
      startY: event.clientY - offset.value.y,
      limits,
    };
  }

  function moveDrag(event) {
    const drag = active.value;
    if (!drag || event.pointerId !== drag.pointerId) return;

    setOffset({ x: event.clientX - drag.startX, y: event.clientY - drag.startY }, drag.limits);
  }

  function releaseDrag() {
    const drag = active.value;
    if (!drag) return;
    active.value = null;
    if (drag.handle.hasPointerCapture(drag.pointerId)) {
      drag.handle.releasePointerCapture(drag.pointerId);
    }
  }

  function endDrag(event) {
    if (event.pointerId === active.value?.pointerId) releaseDrag();
  }

  function fitViewport() {
    releaseDrag();
    const limits = getLimits();
    if (limits) setOffset(offset.value, limits);
  }

  function resetPosition() {
    releaseDrag();
    offset.value = origin;
  }

  onMounted(() => window.addEventListener("resize", fitViewport));
  onUnmounted(() => {
    window.removeEventListener("resize", fitViewport);
    releaseDrag();
  });

  return { dragging, dragStyle, startDrag, moveDrag, endDrag, resetPosition };
}
