export default import.meta.glob<Record<string, unknown>>("./de/{auth,common,home,shell}.json", {
  eager: true,
  import: "default",
});
