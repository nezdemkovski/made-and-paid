export const PUBLIC_NAMESPACES = ["auth", "common", "home", "shell"] as const;

const catalogPath = /(?:^|\/)locales\/([^/]+)\/([^/]+)\.json$/;

export const catalogOf = (path: string) => {
  const match = catalogPath.exec(path);
  if (!match) return undefined;
  const [, tag = "", namespace = ""] = match;
  return {
    tag,
    namespace,
    public: (PUBLIC_NAMESPACES as readonly string[]).includes(namespace),
  };
};

export const catalogChunk = (path: string) => {
  const catalog = catalogOf(path);
  if (!catalog) return null;
  return catalog.public ? `${catalog.tag}-public` : catalog.tag;
};
