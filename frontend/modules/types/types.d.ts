export interface ReelUser {
  username: string;
  initials?: string;
}

export interface Reel {
  id: number;
  userId: number;
  username: string;      // ✅ new
  title: string;
  playback_url: string;
  created_at: string;
  already_seen: boolean;
}


export interface FeedResponse {
  status: string;
  data: {
    items: Reel[];
    cursor: number | null;
  };
}

export interface ReelCardProps {
  reel: Reel;
  onSeen: (id: number) => void;
}
