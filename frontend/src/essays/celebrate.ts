import confetti from "canvas-confetti";

// a short celebratory burst for marking an essay Completed
export function celebrateCompletion() {
  void confetti({
    particleCount: 120,
    spread: 70,
    origin: { y: 0.6 },
  });
}
