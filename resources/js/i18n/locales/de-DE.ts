export default import.meta.glob<Record<string, unknown>>("./de-DE/*.json", {
  eager: true,
  import: "default",
});
