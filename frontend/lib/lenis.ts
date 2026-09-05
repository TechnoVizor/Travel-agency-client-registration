import type Lenis from "lenis";

// Same pattern primefold.ai uses its own Lenis instance for: exposed once
// here so any component (e.g. the footer's "back to top") can trigger a
// smooth scroll through the same instance, instead of a native scrollTo
// that would jump instantly and fight Lenis's next frame.
let instance: Lenis | null = null;

export function registerLenis(lenis: Lenis | null) {
  instance = lenis;
}

export function scrollToTop() {
  if (instance) {
    instance.scrollTo(0);
  } else {
    window.scrollTo({ top: 0, behavior: "smooth" });
  }
}
