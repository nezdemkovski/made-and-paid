import { cn } from "cn";

import { Cat } from "@/components/layout/cats";

export function CatSpot({ src }: { src: string }) {
  return (
    <img
      src={src}
      alt=""
      draggable={false}
      className={cn(
        "cat-spot mb-2 h-28 w-44 max-w-full object-contain sm:h-32 sm:w-50",
        src === Cat.Running && "scale-125",
      )}
    />
  );
}
