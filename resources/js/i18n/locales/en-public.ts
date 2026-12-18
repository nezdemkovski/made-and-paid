export default import.meta.glob<Record<string, unknown>>("./en/{auth,common,home,shell}.json", {
  eager: true,
  import: "default",
});
