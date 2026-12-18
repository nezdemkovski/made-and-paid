export default import.meta.glob<Record<string, unknown>>("./cs/{auth,common,home,shell}.json", {
  eager: true,
  import: "default",
});
