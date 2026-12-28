import { RSort, type PageResponse, type Resource } from "../network/models.ts";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { MdEvent } from "react-icons/md";
import showToast from "~/components/toast.ts";
import ResourceCard from "~/components/resource_card.tsx";
import { Masonry, useInfiniteLoader } from "masonic";
import Loading from "~/components/loading.tsx";
import { useTranslation } from "~/hook/i18n.ts";

const COLUMN_WIDTH = 300;
const COLUMN_GUTTER = 16;
const ROW_GUTTER = 16;

export function isReleaseDateSort(sort: RSort): boolean {
  return sort === RSort.ReleaseDateAsc || sort === RSort.ReleaseDateDesc;
}

interface MonthGroup {
  key: string;
  year: number | null;
  month: number | null;
  items: Resource[];
}

function parseReleaseMonth(
  releaseDate?: string,
): { key: string; year: number; month: number } | null {
  if (!releaseDate) {
    return null;
  }
  const match = releaseDate.match(/^(\d{4})-(\d{2})/);
  if (!match) {
    return null;
  }
  const year = Number.parseInt(match[1], 10);
  const month = Number.parseInt(match[2], 10);
  if (!year || month < 1 || month > 12) {
    return null;
  }
  return {
    key: `${match[1]}-${match[2]}`,
    year,
    month,
  };
}

function groupResourcesByMonth(resources: Resource[]): MonthGroup[] {
  const groups: MonthGroup[] = [];
  const groupMap = new Map<string, MonthGroup>();

  for (const resource of resources) {
    const parsed = parseReleaseMonth(resource.release_date);
    const key = parsed ? parsed.key : "unknown";
    let group = groupMap.get(key);
    if (!group) {
      group = {
        key,
        year: parsed ? parsed.year : null,
        month: parsed ? parsed.month : null,
        items: [],
      };
      groupMap.set(key, group);
      groups.push(group);
    }
    group.items.push(resource);
  }

  return groups;
}

const enMonthFormatter = new Intl.DateTimeFormat("en-US", {
  year: "numeric",
  month: "long",
  timeZone: "UTC",
});

function formatMonthLabel(
  group: MonthGroup,
  t: (key: string) => string,
): string {
  if (group.year === null || group.month === null) {
    return t("Unknown Release Date");
  }
  const format = t("Release Month Format");
  if (format !== "Release Month Format") {
    return format
      .replace("{year}", String(group.year))
      .replace("{month}", String(group.month));
  }
  return enMonthFormatter.format(new Date(Date.UTC(group.year, group.month - 1, 1)));
}

function estimateCardHeight(resource: Resource, columnWidth: number): number {
  const imageHeight =
    resource.image && resource.image.width > 0
      ? (columnWidth * resource.image.height) / resource.image.width
      : 0;
  const titleLines = Math.max(1, Math.ceil(resource.title.length / 18));
  const subtitleHeight = resource.subtitle ? 24 : 0;
  const tagCount = Math.min(resource.tags.length, 10);
  const tagRows = Math.ceil(tagCount / 3);
  return imageHeight + 72 + titleLines * 28 + subtitleHeight + tagRows * 26;
}

function distributeIntoColumns(
  items: Resource[],
  columnCount: number,
  columnWidth: number,
): Resource[][] {
  if (columnCount <= 1) {
    return [items];
  }
  const columns: Resource[][] = Array.from({ length: columnCount }, () => []);
  const heights = new Array<number>(columnCount).fill(0);

  for (const item of items) {
    let shortestIndex = 0;
    for (let i = 1; i < columnCount; i++) {
      if (heights[i] < heights[shortestIndex]) {
        shortestIndex = i;
      }
    }
    columns[shortestIndex].push(item);
    heights[shortestIndex] += estimateCardHeight(item, columnWidth) + ROW_GUTTER;
  }

  return columns;
}

function computeColumnLayout(containerWidth: number): {
  columnCount: number;
  columnWidth: number;
} {
  if (containerWidth <= 0) {
    return { columnCount: 1, columnWidth: COLUMN_WIDTH };
  }
  const columnCount = Math.max(
    1,
    Math.floor((containerWidth + COLUMN_GUTTER) / (COLUMN_WIDTH + COLUMN_GUTTER)),
  );
  const columnWidth =
    (containerWidth - COLUMN_GUTTER * (columnCount - 1)) / columnCount;
  return { columnCount, columnWidth };
}

function MonthlyGroupedResources({
  resources,
  actionBuilder,
  hasMore,
  onLoadMore,
}: {
  resources: Resource[];
  actionBuilder?: (resource: Resource) => React.ReactNode;
  hasMore: boolean;
  onLoadMore: () => void;
}) {
  const { t } = useTranslation();
  const containerRef = useRef<HTMLDivElement>(null);
  const sentinelRef = useRef<HTMLDivElement>(null);
  const [layout, setLayout] = useState<{
    columnCount: number;
    columnWidth: number;
  }>({ columnCount: 1, columnWidth: COLUMN_WIDTH });

  useLayoutEffect(() => {
    const el = containerRef.current;
    if (!el) {
      return;
    }

    const updateLayout = (width: number) => {
      const next = computeColumnLayout(width);
      setLayout((prev) =>
        prev.columnCount === next.columnCount &&
        Math.abs(prev.columnWidth - next.columnWidth) < 1
          ? prev
          : next,
      );
    };

    updateLayout(el.clientWidth);

    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        updateLayout(entry.contentRect.width);
      }
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!hasMore) {
      return;
    }
    const sentinel = sentinelRef.current;
    if (!sentinel) {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          onLoadMore();
        }
      },
      { rootMargin: "300px 0px" },
    );
    observer.observe(sentinel);

    if (sentinel.getBoundingClientRect().top <= window.innerHeight + 300) {
      onLoadMore();
    }

    return () => observer.disconnect();
  }, [hasMore, onLoadMore, resources.length]);

  const groups = useMemo(() => groupResourcesByMonth(resources), [resources]);

  return (
    <div ref={containerRef} className="pt-2">
      {groups.map((group, groupIndex) => {
        const isLastGroup = groupIndex === groups.length - 1;
        const columns = distributeIntoColumns(
          group.items,
          layout.columnCount,
          layout.columnWidth,
        );

        return (
          <section key={group.key} className="mb-6 last:mb-2">
            <div className="sticky top-20 z-1 mb-4">
              <div className="flex items-center gap-2.5 rounded-box border border-base-300/70 bg-base-100/85 px-4 py-2.5 shadow-sm backdrop-blur-md">
                <MdEvent size={20} className="text-primary shrink-0" />
                <h2 className="text-base sm:text-lg font-bold tracking-tight">
                  {formatMonthLabel(group, t)}
                </h2>
                <div className="h-px flex-1 bg-base-300/60 hidden sm:block" />
                <span className="ml-auto sm:ml-0 badge badge-soft badge-primary badge-sm font-medium shrink-0">
                  {isLastGroup && hasMore
                    ? `${group.items.length}+`
                    : group.items.length}
                </span>
              </div>
            </div>
            <div
              className="grid items-start"
              style={{
                gridTemplateColumns: `repeat(${layout.columnCount}, minmax(0, 1fr))`,
                gap: `${COLUMN_GUTTER}px`,
              }}
            >
              {columns.map((columnItems, colIndex) => (
                <div key={colIndex} className="flex flex-col gap-4 min-w-0">
                  {columnItems.map((resource) => (
                    <ResourceCard
                      resource={resource}
                      key={resource.id}
                      action={actionBuilder?.(resource)}
                      showReleaseDate
                    />
                  ))}
                </div>
              ))}
            </div>
          </section>
        );
      })}
      {hasMore && (
        <>
          <div ref={sentinelRef} className="h-1" />
          <Loading />
        </>
      )}
    </div>
  );
}

export default function ResourcesView({
  loader,
  storageKey,
  actionBuilder,
  initialData,
  groupByReleaseMonth = false,
}: {
  loader: (page: number) => Promise<PageResponse<Resource>>;
  storageKey?: string;
  actionBuilder?: (resource: Resource) => React.ReactNode;
  initialData?: PageResponse<Resource>;
  groupByReleaseMonth?: boolean;
}) {
  const [data, setData] = useState<Resource[]>(initialData?.data ?? []);
  const pageRef = useRef(initialData ? 2 : 1);
  const totalPagesRef = useRef(initialData?.totalPages ?? 1);
  const [hasMore, setHasMore] = useState(
    (initialData ? 2 : 1) <= (initialData?.totalPages ?? 1),
  );
  const isLoadingRef = useRef(false);
  const isMountedRef = useRef(true);
  const [isClient, setIsClient] = useState(false);

  useEffect(() => {
    isMountedRef.current = true;
    setIsClient(true);
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const loadPage = useCallback(async () => {
    if (pageRef.current > totalPagesRef.current) return;
    if (isLoadingRef.current) return;
    isLoadingRef.current = true;
    const res = await loader(pageRef.current);
    if (!isMountedRef.current) return;
    if (!res.success) {
      showToast({ message: res.message, type: "error" });
      setHasMore(false);
    } else {
      isLoadingRef.current = false;
      pageRef.current = pageRef.current + 1;
      totalPagesRef.current = res.totalPages ?? 1;
      setHasMore(pageRef.current <= totalPagesRef.current);
      const nextItems = res.data ?? [];
      setData((prev) => {
        if (nextItems.length === 0) {
          return prev;
        }
        const seen = new Set(prev.map((item) => item.id));
        const uniqueNext = nextItems.filter((item) => !seen.has(item.id));
        return uniqueNext.length > 0 ? [...prev, ...uniqueNext] : prev;
      });
    }
  }, [loader]);

  useEffect(() => {
    if (isClient && !initialData) {
      loadPage();
    }
  }, [loadPage, isClient, initialData]);

  const maybeLoadMore = useInfiniteLoader(loadPage);

  if (!isClient) {
    return <></>;
  }

  if (groupByReleaseMonth) {
    return (
      <MonthlyGroupedResources
        resources={data}
        actionBuilder={actionBuilder}
        hasMore={hasMore}
        onLoadMore={loadPage}
      />
    );
  }

  return (
    <div className={"pt-2"}>
      <Masonry
        onRender={maybeLoadMore}
        columnWidth={COLUMN_WIDTH}
        items={data}
        columnGutter={COLUMN_GUTTER}
        rowGutter={ROW_GUTTER}
        render={(e) => {
          return (
            <ResourceCard
              resource={e.data}
              key={e.data.id}
              action={actionBuilder?.(e.data)}
            />
          );
        }}
      ></Masonry>
      {hasMore && <Loading />}
    </div>
  );
}
