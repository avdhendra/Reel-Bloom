"use client";

import React, { useEffect, useRef, useState } from "react";

import { api } from "@/modules/utils/utils";
import ReelCard from "../shared/ReelCard";
import { FeedResponse, Reel } from "@/modules/types/types";

const Reels: React.FC = () => {
  const [reels, setReels] = useState<Reel[]>([]);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState<boolean>(true);

  const [isInitialLoading, setIsInitialLoading] = useState<boolean>(true);
  const [isLoadingMore, setIsLoadingMore] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  const loadMoreRef = useRef<HTMLDivElement | null>(null);

  // Initial load
  useEffect(() => {
    const loadInitial = async () => {
      try {
        setIsInitialLoading(true);
        setError(null);

        const res = await api.get<FeedResponse>("/reel/feed", {
          params: { cursor: null, limit: 5 },
        });

        const items = res.data.data.items || [];
        const cursor = res.data.data.cursor;

        setReels(items);
        setNextCursor(cursor !== null ? String(cursor) : null);
        setHasMore(items.length > 0 && cursor !== null);
      } catch (err) {
        console.error(err);
        setError("Failed to load reels.");
      } finally {
        setIsInitialLoading(false);
      }
    };

    loadInitial();
  }, []);

  // Load more when sentinel visible
  useEffect(() => {
    const el = loadMoreRef.current;
    if (!el) return;

    const observer = new IntersectionObserver(
      (entries) => {
        const first = entries[0];
        if (!first.isIntersecting) return;
        if (!hasMore || isLoadingMore || isInitialLoading) return;

         loadMoreReels();
      },
      {
        rootMargin: "200px",
      }
    );

    observer.observe(el);
    return () => observer.disconnect();
    
  }, [hasMore, isLoadingMore, isInitialLoading, nextCursor, reels.length]);

  const loadMoreReels = async () => {
    if (!hasMore) return;

    try {
      setIsLoadingMore(true);
      setError(null);

      const currentCursor = nextCursor;

      const res = await api.get<FeedResponse>("/reel/feed", {
        params: { cursor: currentCursor, limit: 5 },
      });

      const newItems = res.data.data.items || [];
      const cursor = res.data.data.cursor;
      const newCursor = cursor !== null ? String(cursor) : null;

    
      if (newItems.length === 0) {
        setHasMore(false);
        setNextCursor(newCursor);
        return;
      }

      
      setReels((prev) => {
        const existingIds = new Set(prev.map((r) => r.id));
        const filtered = newItems.filter((r) => !existingIds.has(r.id));
        return [...prev, ...filtered];
      });

      
      if (newCursor === null || newCursor === currentCursor) {
        setHasMore(false);
      }

      setNextCursor(newCursor);
    } catch (err) {
      console.error(err);
      setError("Failed to load more reels.");
    } finally {
      setIsLoadingMore(false);
    }
  };

  const markReelSeen = async (id: number) => {
    try {
      await api.post(`/reel/${id}/seen`);

      // Update local state so UI shows "Seen"
      setReels((prev) =>
        prev.map((reel) =>
          reel.id === id ? { ...reel, already_seen: true } : reel
        )
      );
    } catch (err) {
      console.error("Failed to mark seen", err);
    }
  };

  return (
    <main className="min-h-screen w-full flex justify-center  pb-24 pt-4">
      <div className="w-full max-w-md flex flex-col gap-6">
        {isInitialLoading && (
          <div className="text-center text-muted-foreground pt-10">
            Loading reels...
          </div>
        )}

        {error && !isInitialLoading && (
          <div className="text-center text-red-500 pt-4">{error}</div>
        )}

        {reels.map((reel,index) => (
          <ReelCard key={index} reel={reel} onSeen={markReelSeen} />
        ))}

        {/* Infinite scroll sentinel */}
        <div
          ref={loadMoreRef}
          className="h-10 flex items-center justify-center"
        >
          {isLoadingMore && (
            <span className="text-xs text-muted-foreground">
              Loading more...
            </span>
          )}
          {!hasMore && !isInitialLoading && reels.length > 0 && (
            <span className="text-xs text-muted-foreground">
              You&apos;re all caught up 🎉
            </span>
          )}
        </div>
      </div>
    </main>
  );
};

export default Reels;
