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
