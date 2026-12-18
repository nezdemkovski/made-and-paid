export function isActive(url: string, href: string, exact = false) {
  const [path = "", query] = url.split("?");
  const [base = "", hrefQuery] = href.split("?");
  if (hrefQuery) {
    const params = new URLSearchParams(query);
    return (
      path === base &&
      [...new URLSearchParams(hrefQuery)].every(([key, value]) => params.get(key) === value)
    );
  }
  return exact ? path === base : path === base || path.startsWith(`${base}/`);
}
