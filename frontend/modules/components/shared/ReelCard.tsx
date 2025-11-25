import { Avatar } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { ReelCardProps } from "@/modules/types/types";
import { AvatarFallback } from "@radix-ui/react-avatar";
import { Play, Volume2, VolumeX } from "lucide-react";
import { useEffect, useRef, useState } from "react";



const ReelCard: React.FC<ReelCardProps> = ({ reel, onSeen }) => {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);

  const [muted, setMuted] = useState<boolean>(true);
  const [hasMarkedSeen, setHasMarkedSeen] = useState<boolean>(false);
  const [isInView, setIsInView] = useState<boolean>(false);

  // Auto-play/pause when card is in view
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[0];
        const inView = entry.isIntersecting;
        setIsInView(inView);

        if (!videoRef.current) return;

        if (inView) {
          videoRef.current
            .play()
            .catch(() => {
              // autoplay can be blocked; ignore
            });
        } else {
          videoRef.current.pause();
        }
      },
      { threshold: 0.6 }
    );

    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  // Mark as seen when 80% watched or when ended
  const handleProgress = (el: HTMLVideoElement, force = false) => {
    if (hasMarkedSeen) return;

    const duration = el.duration;
    const current = el.currentTime;
    if (!duration || Number.isNaN(duration)) return;

    const ratio = current / duration;
    if (force || ratio >= 0.8) {
      onSeen(reel.id);
      setHasMarkedSeen(true);
    }
  };

  const toggleMute = () => {
    if (!videoRef.current) return;
    const nextMuted = !muted;
    setMuted(nextMuted);
    videoRef.current.muted = nextMuted;
  };

  const initials =reel.username||"U";

  return (
    <Card
      ref={containerRef}
      className={cn(
        "relative w-full overflow-hidden bg-black text-white rounded-3xl shadow-xl border border-zinc-800",
        "h-[70vh] flex flex-col"
      )}
    >
      <div className="relative flex-1 bg-black">
        <video
          ref={videoRef}
          src={reel.playback_url}
          className="h-full w-full object-cover"
          playsInline
          muted={muted}
          loop
          autoPlay={false}
          onTimeUpdate={(e) => handleProgress(e.currentTarget)}
          onEnded={(e) => handleProgress(e.currentTarget, true)}
        />

        {/* Bottom gradient */}
        <div className="pointer-events-none absolute inset-x-0 bottom-0 h-40  from-black/80 via-black/40 to-transparent" />

        {/* Top left: user pill */}
        <div className="absolute top-3 left-3 flex items-center gap-2 bg-black/40 px-3 py-1.5 rounded-full backdrop-blur">
          <Avatar className="h-7 w-7 border border-white/20">
            <AvatarFallback className="text-xs bg-zinc-900">
              {initials}
            </AvatarFallback>
          </Avatar>
          <span className="text-xs font-medium">
            {reel.userId || "Unknown"}
          </span>
        </div>

        {/* Top right: status & mute */}
        <div className="absolute top-3 right-3 flex flex-col gap-2 items-end">
          <div className="bg-black/40 px-2 py-1 rounded-full text-[10px] uppercase tracking-wide">
            {isInView ? "Playing" : "Paused"}
          </div>
          <button
            type="button"
            onClick={toggleMute}
            className="bg-black/50 rounded-full p-2 border border-white/10 hover:bg-black/70 transition"
          >
            {muted ? (
              <VolumeX className="h-4 w-4" />
            ) : (
              <Volume2 className="h-4 w-4" />
            )}
          </button>
        </div>

        {/* Bottom caption */}
        <div className="absolute bottom-3 left-3 right-3 flex flex-col gap-2">
          {reel.title && (
            <p className="text-sm leading-snug line-clamp-3 drop-shadow">
              {reel.title}
            </p>
          )}
        </div>
      </div>

      {/* Bottom bar */}
      <div className="flex items-center justify-between px-4 py-3 bg-black/80 border-t border-zinc-800">
        <div className="flex items-center gap-2 text-xs text-zinc-300">
          <Play className="h-3 w-3" />
          <span>{hasMarkedSeen ? "Seen" : "Keep watching..."}</span>
        </div>

        <Button
          size="sm"
          variant="outline"
          className="border-white/20 text-xs bg-white/5 hover:bg-white/10"
          onClick={() => {
            if (videoRef.current) {
              videoRef.current.currentTime = 0;
              void videoRef.current.play().catch(() => {});
            }
          }}
        >
          Replay
        </Button>
      </div>
    </Card>
  );
};
export default ReelCard