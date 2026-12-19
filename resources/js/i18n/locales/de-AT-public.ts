export default import.meta.glob<Record<string, unknown>>("./de-AT/{auth,common,home,shell}.json", {
  eager: true,
  import: "default",
});
