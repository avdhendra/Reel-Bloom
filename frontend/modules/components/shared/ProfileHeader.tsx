"use client";

import { useEffect, useState } from "react";
import { api } from "@/modules/utils/utils";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { useRouter } from "next/navigation";
import { LogOut, Settings, User2 } from "lucide-react";

type MeResponse = {
  id: number;
  username: string;
  email: string;
  created_at: string;
};

export default function ProfileHeader() {
  const router = useRouter();
  const [user, setUser] = useState<MeResponse | null>(null);

  useEffect(() => {
    const fetchMe = async () => {
      try {
        const res = await api.get<{ data: MeResponse }>("/reel/user");
        setUser(res.data.data);
      } catch (err) {
        console.error("Failed to load current user", err);
        // if unauthorized, go back to sign-in
        router.replace("/sign-in");
      }
    };

    void fetchMe();
  }, [router]);

  const logout = async () => {
    try {
      await api.post("/auth/logout");
    } catch (err) {
      console.error("logout error", err);
    } finally {
      router.replace("/sign-in");
    }
  };

  const initials = user?.username?.[0]?.toUpperCase() ?? "U";

  return (
    <header className="flex items-center justify-between px-4 py-3">
      <div className="flex items-center gap-3">
        <Avatar className="h-12 w-12">
          <AvatarFallback className="bg-gradient-to-br from-pink-500 to-purple-600 text-white font-bold text-lg flex items-center justify-center">
            {initials}
          </AvatarFallback>
        </Avatar>
        <div className="leading-tight">
          <div className="flex items-center gap-1">
            <User2 className="h-4 w-4 text-muted-foreground" />
            <h1 className="font-semibold text-lg">
              {user?.username ?? "Profile"}
            </h1>
          </div>
          <p className="text-muted-foreground text-xs">
            Your uploaded reels
          </p>
        </div>
      </div>

      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline" size="icon">
            <Settings className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-44">
          <DropdownMenuItem
            onClick={() => {
              // placeholder for settings page
              alert("Account settings coming soon!");
            }}
          >
            <Settings className="mr-2 h-4 w-4" />
            <span>Account settings</span>
          </DropdownMenuItem>
          <DropdownMenuItem
            className="text-red-500"
            onClick={logout}
          >
            <LogOut className="mr-2 h-4 w-4" />
            <span>Logout</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </header>
  );
}
