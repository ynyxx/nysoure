/**
 * Pick one of the cover candidates returned by the API for each resource.
 *
 * This runs on the frontend when an API response arrives (including during SSR)
 * and stores the chosen image in the response object. React can therefore render
 * the final cover immediately on both server and client, without a first image
 * followed by a post-hydration swap.
 */
export function randomizeResourceCovers(value: unknown): void {
  if (Array.isArray(value)) {
    for (const item of value) randomizeResourceCovers(item);
    return;
  }
  if (value === null || typeof value !== "object") return;

  const record = value as Record<string, unknown>;
  if (Array.isArray(record.coverImages) && record.coverImages.length > 0) {
    const candidates = record.coverImages;
    record.image = candidates[Math.floor(Math.random() * candidates.length)];
  }

  for (const [key, child] of Object.entries(record)) {
    if (key === "coverImages" || key === "image") continue;
    if (child !== null && typeof child === "object") randomizeResourceCovers(child);
  }
}
