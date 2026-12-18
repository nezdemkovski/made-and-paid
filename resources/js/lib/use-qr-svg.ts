import { useEffect, useState } from "react";

export function useQrSvg(text: string) {
  const [made, setMade] = useState<{ text: string; svg: string } | null>(null);
  useEffect(() => {
    let current = true;
    void import("qrcode")
      .then(({ default: QRCode }) => QRCode.toString(text, { type: "svg", margin: 0 }))
      .then((svg) => current && setMade({ text, svg }));
    return () => {
      current = false;
    };
  }, [text]);
  return made?.text === text ? made.svg : null;
}
