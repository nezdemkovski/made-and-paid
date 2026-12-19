export default import.meta.glob<Record<string, unknown>>("./de-AT/*.json", {
  eager: true,
  import: "default",
});
