export const estimatePdfUrl = (id: number, download = false) =>
  `/estimates/${id}/pdf${download ? "?download=1" : ""}`;

export const webEstimatePath = (e: { token: string }) => `/public/estimates/${e.token}`;
