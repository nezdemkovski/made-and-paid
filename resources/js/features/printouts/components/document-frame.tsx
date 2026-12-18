import { useState } from "react";

export function DocumentFrame({ src, title }: { src: string; title: string }) {
  const [height, setHeight] = useState(1100);
  return (
    <iframe
      title={title}
      src={src}
      onLoad={(e) => {
        const doc = e.currentTarget.contentDocument;
        if (doc?.body) setHeight(Math.max(doc.body.scrollHeight, 900));
      }}
      style={{ "--frame-h": `${height}px` } as React.CSSProperties}
      className="h-(--frame-h) w-full overflow-hidden rounded-2xl bg-white"
    />
  );
}
