import { useEffect, useRef } from "react";

export type SaveState = "idle" | "saving" | "saved";

const CLOSE_MS = 420;
// Check draw (280ms) plus its pop (200ms delay + 360ms), from index.css
const CHECK_MS = 560;
const ARC_START = 26; // percent of the circle the spinning arc covers
const SPIN_DEG_PER_MS = 0.42;

const prefersReducedMotion = () =>
  window.matchMedia("(prefers-reduced-motion: reduce)").matches;

// A ring that spins while saving, closes on success and draws a check inside,
// then calls onSavedShown once the check has finished. Strokes use currentColor.
export function SaveProgressIcon({
  state,
  onSavedShown,
  className,
}: {
  state: SaveState;
  onSavedShown: () => void;
  className?: string;
}) {
  const arcRef = useRef<SVGCircleElement>(null);
  const checkRef = useRef<SVGPathElement>(null);
  const anim = useRef({ angle: -90, len: ARC_START, raf: 0 });
  const onSavedShownRef = useRef(onSavedShown);
  onSavedShownRef.current = onSavedShown;

  useEffect(() => {
    const a = anim.current;
    const check = checkRef.current;
    const reduce = prefersReducedMotion();
    const paint = () => {
      arcRef.current?.setAttribute("stroke-dasharray", `${a.len} 100`);
      arcRef.current?.setAttribute("transform", `rotate(${a.angle} 12 12)`);
    };
    cancelAnimationFrame(a.raf);

    if (state === "idle") {
      a.angle = -90;
      a.len = ARC_START;
      check?.classList.remove("save-check-drawn");
      paint();
      return;
    }

    if (state === "saving") {
      a.angle = -90;
      a.len = ARC_START;
      check?.classList.remove("save-check-drawn");
      paint();
      if (reduce) return;
      let last = performance.now();
      const spin = (t: number) => {
        a.angle += SPIN_DEG_PER_MS * (t - last);
        last = t;
        paint();
        a.raf = requestAnimationFrame(spin);
      };
      a.raf = requestAnimationFrame(spin);
      return () => cancelAnimationFrame(a.raf);
    }

    // state === "saved"
    let holdTimer = 0;
    const showCheck = () => {
      check?.classList.add("save-check-drawn");
      holdTimer = window.setTimeout(
        () => onSavedShownRef.current(),
        reduce ? 0 : CHECK_MS,
      );
    };
    if (reduce) {
      a.len = 100;
      paint();
      showCheck();
    } else {
      const start = performance.now();
      const startLen = a.len;
      let last = start;
      const close = (t: number) => {
        const p = Math.min(1, (t - start) / CLOSE_MS);
        const eased = 1 - (1 - p) ** 3;
        a.len = startLen + (100 - startLen) * eased;
        a.angle += SPIN_DEG_PER_MS * (1 - eased) * (t - last);
        last = t;
        paint();
        if (p < 1) a.raf = requestAnimationFrame(close);
        else showCheck();
      };
      a.raf = requestAnimationFrame(close);
    }
    return () => {
      cancelAnimationFrame(a.raf);
      clearTimeout(holdTimer);
    };
  }, [state]);

  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" className={className}>
      <circle
        ref={arcRef}
        cx="12"
        cy="12"
        r="10"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.25"
        strokeLinecap="round"
        pathLength={100}
        strokeDasharray={`${ARC_START} 100`}
        transform="rotate(-90 12 12)"
      />
      <path
        ref={checkRef}
        className="save-check"
        d="M8 12.4l2.7 2.7 5.3-5.7"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.25"
        strokeLinecap="round"
        strokeLinejoin="round"
        pathLength={100}
      />
    </svg>
  );
}
