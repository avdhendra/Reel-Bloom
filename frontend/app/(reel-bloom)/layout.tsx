import { Navbar, SessionDialogProvider } from "@/modules/components";
import React from "react";

type Props = {
  children: React.ReactNode;
};

// Note: name should be capitalized for Next.js layouts
export default function Layout({ children }: Props) {
  return (
    <SessionDialogProvider>
      <div className="min-h-screen flex flex-col">
        {/* Main content area */}
        <main className="flex-1 flex justify-center items-center p-4 pb-24 overflow-y-auto">
          {children}
        </main>

        {/* Navbar at the bottom */}
        <Navbar />
      </div>
    </SessionDialogProvider>
  );
}
