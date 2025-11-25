"use client";

import { useEffect, useRef, useState } from "react";
import { api } from "@/modules/utils/utils";

import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import ProfileHeader from "../shared/ProfileHeader";
import { ChevronLeft, ChevronRight, Play } from "lucide-react";

type Reel = {
  id: number;
  userId: number;
  title: string;
  playback_url: string;
  created_at: string;
};

type FeedResponse = {
  items: Reel[];
  cursor: number | null;
};

export default function ProfileClient() {
  const [reels, setReels] = useState<Reel[]>([]);
  const [cursor, setCursor] = useState<number | null>(null);
  const [hasMore, setHasMore] = useState(true);
  const [isLoading, setIsLoading] = useState(false);

  const loadMoreRef = useRef<HTMLDivElement | null>(null);
  const [activeIndex, setActiveIndex] = useState<number | null>(null);

  // initial load
  useEffect(() => {
    void loadReels(true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const loadReels = async (initial = false) => {
    if (!initial && (!hasMore || isLoading)) return;

    try {
      setIsLoading(true);

      const res = await api.get<{ data: FeedResponse }>("/reel/my-feed", {
        params: { cursor: initial ? null : cursor, limit: 21 },
      });

      const { items, cursor: nextCursor } = res.data.data;

      // de-dupe by id so we never show duplicates
      setReels((prev) => {
        const existing = new Set(prev.map((r) => r.id));
        const merged = [...prev];
        for (const r of items) {
          if (!existing.has(r.id)) merged.push(r);
        }
        return merged;
      });

      setCursor(nextCursor);
      setHasMore(nextCursor !== null);
    } catch (err) {
      console.error("Failed to load my reels", err);
    } finally {
      setIsLoading(false);
    }
  };

  // infinite scroll observer
  useEffect(() => {
    const el = loadMoreRef.current;
    if (!el) return;

    const observer = new IntersectionObserver((entries) => {
      const first = entries[0];
      if (!first.isIntersecting) return;
      if (!hasMore || isLoading) return;

      void loadReels(false);
    });

    observer.observe(el);
    return () => observer.disconnect();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const activeReel = activeIndex !== null ? reels[activeIndex] : null;

  const goPrev = () => {
    setActiveIndex((idx) => (idx !== null && idx > 0 ? idx - 1 : idx));
  };

  const goNext = () => {
    setActiveIndex((idx) =>
      idx !== null && idx < reels.length - 1 ? idx + 1 : idx
    );
  };

  return (
    <main className="min-h-screen flex justify-center py-6">
      <div className="w-full  rounded-xl bg-white shadow-sm border border-slate-200 overflow-hidden">
        <ProfileHeader />

        {/* divider */}
        <div className="border-t border-slate-100" />

        {/* GRID */}
        <div className="p-3">
          {reels.length === 0 && !isLoading && (
            <p className="text-center text-xs text-muted-foreground py-10">
              You haven&apos;t posted any reels yet.
            </p>
          )}

          <div className="grid grid-cols-3 gap-[3px]">
            {reels.map((reel, index) => (
              <button
                key={reel.id}
                className="relative aspect-square bg-black overflow-hidden group"
                onClick={() => setActiveIndex(index)}
              >
                <video
                  src={reel.playback_url}
                  muted
                  preload="metadata"
                  playsInline
                  className="w-80 h-80 object-cover"
                />
                <div className="absolute inset-0 bg-black/20 opacity-0 group-hover:opacity-100 transition flex items-center justify-center">
                  <Play className="h-6 w-6 text-white" />
                </div>
              </button>
            ))}
          </div>

          <div
            ref={loadMoreRef}
            className="h-10 flex items-center justify-center text-xs text-muted-foreground"
          >
            {isLoading && <span>Loading…</span>}
            {!isLoading && !hasMore && reels.length > 0 && (
              <span>All your reels are shown 🎉</span>
            )}
          </div>
        </div>

        {/* MODAL VIEWER */}
        {activeIndex!==null && <Dialog
          open={activeIndex !== null}
          onOpenChange={() => setActiveIndex(null)}
          
        >
          <DialogTitle>Reel </DialogTitle>

          <DialogContent className="bg-black  p-0   border-none">
            {activeReel && (
              <div className="relative flex flex-col items-center ">
                <video
                  src={activeReel.playback_url}
                  controls
                  autoPlay
                  playsInline
                  className="w-full max-h-[90vh] bg-black"
                />
                <div className="w-80">

                <p className="py-2 text-center text-sm truncate px-3">
                  {activeReel.title}
                </p>
                </div>


                {/* Prev / Next */}
                <div className="absolute left-1 top-1/2 -translate-y-1/2">
                  <Button
                    size="icon"
                    variant="ghost"
                    disabled={activeIndex === 0}
                    onClick={goPrev}
                    className="bg-black/40 hover:bg-black/60 text-white"
                  >
                    <ChevronLeft className="h-4 w-4" />
                  </Button>
                </div>
                <div className="absolute right-1 top-1/2 -translate-y-1/2">
                  <Button
                    size="icon"
                    variant="ghost"
                    disabled={activeIndex === reels.length - 1}
                    onClick={goNext}
                    className="bg-black/40 hover:bg-black/60 text-white"
                  >
                    <ChevronRight className="h-4 w-4" />
                  </Button>
                </div>
              </div>
            )}
          </DialogContent>
        </Dialog>}
      </div>
    </main>
  );
}
