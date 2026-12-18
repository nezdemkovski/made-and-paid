export default import.meta.glob<Record<string, unknown>>("./cs/*.json", {
  eager: true,
  import: "default",
});
