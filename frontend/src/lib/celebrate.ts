import confetti from "canvas-confetti";

function themeGreen(): string {
  const value = getComputedStyle(document.documentElement)
    .getPropertyValue("--color-dark-green")
    .trim();
  return value || "#19664c";
}

// a short celebratory burst for marking an essay Completed
export function celebrateCompletion() {
  const color = themeGreen();
  const origins = [0.1, 0.3, 0.5, 0.7, 0.9];
  origins.forEach((x) => {
    void confetti({
      particleCount: 100,
      angle: 270,
      spread: 100,
      startVelocity: 20,
      origin: { x, y: 0 },
      colors: [color],
    });
  });
}

// a small burst out of the given element, for checking a task off
export function celebrateFrom(element: Element) {
  const rect = element.getBoundingClientRect();
  void confetti({
    particleCount: 40,
    spread: 70,
    startVelocity: 25,
    gravity: 0.9,
    ticks: 120,
    scalar: 0.8,
    origin: {
      x: (rect.left + rect.width / 2) / window.innerWidth,
      y: (rect.top + rect.height / 2) / window.innerHeight,
    },
    colors: [themeGreen()],
    disableForReducedMotion: true,
  });
}
