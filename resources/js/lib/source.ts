const repository =
  import.meta.env.VITE_SOURCE_REPOSITORY || "https://github.com/nezdemkovski/made-and-paid";
const revision = import.meta.env.VITE_SOURCE_REVISION;

export const sourceUrl = revision ? `${repository}/tree/${revision}` : repository;
export const contributingUrl = `${repository}/blob/${revision || "HEAD"}/CONTRIBUTING.md`;
