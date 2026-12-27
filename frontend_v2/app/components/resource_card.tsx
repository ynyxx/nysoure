import type { Resource } from "../network/models.ts";
import { network } from "../network/network.ts";
import { useNavigate } from "react-router";
import Badge from "~/components/badge.tsx";
import React from "react";
import { MdEvent } from "react-icons/md";
import { useRandomCover } from "~/hook/cover";

function extractReleaseDate(releaseDate?: string): string | null {
  if (!releaseDate) {
    return null;
  }
  const match = releaseDate.match(/^(\d{4}-\d{2}-\d{2})/);
  return match ? match[1] : null;
}

export default function ResourceCard({
  resource,
  action,
  showReleaseDate = false,
}: {
  resource: Resource;
  action?: React.ReactNode;
  showReleaseDate?: boolean;
}) {
  const navigate = useNavigate();
  const releaseDateText = showReleaseDate
    ? extractReleaseDate(resource.release_date)
    : null;

  const cover = useRandomCover(resource);

  let tags = resource.tags;
  if (tags.length > 10) {
    tags = tags.slice(0, 10);
  }

  return (
    <a
      href={`/resources/${resource.id}`}
      className={"cursor-pointer block"}
      onClick={(e) => {
        e.preventDefault();
        navigate(`/resources/${resource.id}`);
      }}
    >
      <div
        className={
          "card shadow hover:shadow-md transition-shadow bg-base-100/40 backdrop-blur-xs"
        }
      >
        {cover != null && (
          <figure>
            <img
              src={network.getResampledImageUrl(cover.id)}
              alt="cover"
              style={{
                width: "100%",
                aspectRatio: cover.width / cover.height,
              }}
            />
          </figure>
        )}
        <div className="flex flex-col p-4">
          <h2 className="card-title break-all">{resource.title}</h2>
          {resource.subtitle && (
            <p className="text-sm text-base-content/60 break-all mt-0.5">
              {resource.subtitle}
            </p>
          )}
          <div className="h-2"></div>
          <p>
            {tags.map((tag) => {
              return (
                <Badge key={tag.id} className={"m-0.5"}>
                  {tag.name}
                </Badge>
              );
            })}
          </p>
          <div className="h-2"></div>
          <div className="flex items-center gap-2">
            <div className="avatar shrink-0">
              <div className="w-6 rounded-full">
                <img src={network.getUserAvatar(resource.author)} />
              </div>
            </div>
            <div className="text-sm min-w-0 truncate">
              {resource.author.username}
            </div>
            <div className="flex-1"></div>
            {releaseDateText && (
              <div className="inline-flex items-center gap-1 text-xs text-base-content/70 shrink-0 whitespace-nowrap">
                <MdEvent size={14} className="shrink-0" />
                <span>{releaseDateText}</span>
              </div>
            )}
            {action}
          </div>
        </div>
      </div>
    </a>
  );
}
