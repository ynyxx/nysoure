import { useEffect, useState } from "react";
import type { Image, Resource } from "~/network/models";

/**
 * Pick a random cover for a resource after hydration. The first cover is
 * rendered on the server so SSR markup stays deterministic and hydration does
 * not warn; client-side randomization happens once per resource mount.
 */
export function useRandomCover(resource: Resource | undefined): Image | undefined {
  const candidates =
    resource?.coverImages?.length
      ? resource.coverImages
      : resource?.image
        ? [resource.image]
        : [];
  const candidateKey = `${resource?.id ?? ""}:${candidates.map((image) => image.id).join(",")}`;
  const [coverId, setCoverId] = useState<number | undefined>(candidates[0]?.id);

  useEffect(() => {
    if (candidates.length === 0) {
      setCoverId(undefined);
      return;
    }
    const chosen = candidates[Math.floor(Math.random() * candidates.length)];
    setCoverId(chosen.id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [candidateKey]);

  return candidates.find((image) => image.id === coverId) ?? candidates[0];
}
