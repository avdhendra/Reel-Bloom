"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";

import {
  Home,
  Upload,
  User,
} from "lucide-react";

const navItems = [
  {
    label: "Reels",
    href: "/reels",
    icon: Home,
  },
  {
    label: "Upload",
    href: "/upload-reels",
    icon: Upload,
  },
  {
    label: "Profile",
    href: "/profile",
    icon: User,
  },
];

const Navbar=()=> {
  const pathname = usePathname();

  return (
    <nav className="fixed bottom-0 left-0 right-0 z-50 bg-white border-t shadow-sm">
      <ul className="flex items-center justify-around py-3">
        {navItems.map((item) => {
          const Icon = item.icon;
          const isActive = pathname.startsWith(item.href);

          return (
            <li key={item.href}>
              <Link
                href={item.href}
                className={cn(
                  "flex flex-col items-center justify-center text-xs",
                  "transition-colors",
                  isActive ? "text-blue-600" : "text-muted-foreground",
                )}
              >
                <Icon
                  className={cn(
                    "h-6 w-6 mb-1 transition-colors",
                    isActive ? "text-blue-600" : "text-muted-foreground"
                  )}
                />
                <span>{item.label}</span>
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
export default Navbar
