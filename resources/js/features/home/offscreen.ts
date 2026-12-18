export function pauseOffscreen(node: Element | null) {
  if (!node) return;
  const observer = new IntersectionObserver(([entry]) =>
    node.toggleAttribute("data-offscreen", !entry.isIntersecting),
  );
  observer.observe(node);
  return () => observer.disconnect();
}
