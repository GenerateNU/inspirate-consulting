import { useLayoutEffect, type RefObject } from "react";

const GLIDE = "transform 220ms cubic-bezier(0.22, 1, 0.36, 1)";
// Bigger moves, like jumping back to the newest message, snap instead.
const MAX_GLIDE_PX = 400;

/** Marks the elements the glide measures against. */
export const GLIDE_ANCHOR = { "data-glide-anchor": "" };

/**
 * Smooths the jumps in a bottom-anchored message list. When something below
 * the reader grows or shrinks (the typing indicator, a new message, the
 * composer resizing), the browser moves everything above it at once. This
 * measures how far the newest anchor moved, puts it back with a transform,
 * and eases it to its new place.
 */
export function useBottomGlide(
  scrollerRef: RefObject<HTMLElement | null>,
  contentRef: RefObject<HTMLElement | null>,
) {
  useLayoutEffect(() => {
    const scroller = scrollerRef.current;
    const content = contentRef.current;
    if (!scroller || !content) return;

    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
    let anchor: Element | null = null;
    // The anchor's top without the glide's transform.
    let anchorTop = 0;

    const currentShift = () =>
      new DOMMatrixReadOnly(getComputedStyle(content).transform).m42;

    const measure = () => {
      const anchors = content.querySelectorAll("[data-glide-anchor]");
      anchor = anchors[anchors.length - 1] ?? null;
      anchorTop = anchor
        ? anchor.getBoundingClientRect().top - currentShift()
        : 0;
    };

    const glide = () => {
      if (anchor?.isConnected && !reducedMotion.matches) {
        const shift = currentShift();
        const moved = anchorTop - (anchor.getBoundingClientRect().top - shift);
        if (Math.abs(moved) > 1 && Math.abs(moved) < MAX_GLIDE_PX) {
          // Start from where it was on screen, then ease to the new place.
          content.style.transition = "none";
          content.style.transform = `translateY(${shift + moved}px)`;
          void content.offsetHeight;
          content.style.transition = GLIDE;
          content.style.transform = "";
        }
      }
      measure();
    };

    // Runs after layout and before paint, so the jump is never drawn.
    const observer = new ResizeObserver(glide);
    observer.observe(content);
    observer.observe(scroller);
    scroller.addEventListener("scroll", measure, { passive: true });
    return () => {
      observer.disconnect();
      scroller.removeEventListener("scroll", measure);
    };
  }, [scrollerRef, contentRef]);
}
