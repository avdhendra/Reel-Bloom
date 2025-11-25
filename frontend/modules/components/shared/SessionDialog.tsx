"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import {
  SessionEvent,
  subscribeToSessionEvents,
} from "@/modules/utils/session-events";

type Mode = "first" | "second" | null;

const SessionDialogProvider = ({ children }: { children: React.ReactNode }) => {
  const [open, setOpen] = useState(false);
  const [mode, setMode] = useState<Mode>(null);
  const router = useRouter();


  useEffect(() => {
    const unsubscribe = subscribeToSessionEvents((event: SessionEvent) => {
     
      if (event.type === "401") {
        // 1st 401 -> first mode, subsequent 401 -> second mode
        if (event.count === 1) {
          setMode("first");
        } else {
          setMode("second");
        }
        setOpen(true);
      }
    });

    return () => {
      unsubscribe(); // ignore boolean result
    };
  }, []);

  const handleExit = () => {
    setOpen(false);
    setMode(null);

    // Optional: call backend logout endpoint
    // await api.post("/v1/auth/logout").catch(() => {})

    // Clear any client-side state if needed (React Query, caches, etc.)

    // Redirect user out of the app (e.g., to login page)
    router.push("/sign-in");
  };

  const handleRelogin = () => {
    // Close dialog and send user to login page
    setOpen(false);
    router.push("/sign-in");

    // If, after they try to use the app again, a 401 happens again,
    // interceptor will fire again and show second dialog.
  };

  const isFirst = mode === "first";
  const isSecond = mode === "second";

  return (
    <>
      {children}
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {isFirst ? "Session issue detected" : "Your session has expired"}
            </DialogTitle>
            <DialogDescription>
              {isFirst
                ? "We detected a problem with your session (401 unauthorized). You can re-login to continue or exit the application."
                : "Your session appears to be invalid or expired again. Please log out and exit the application."}
            </DialogDescription>
          </DialogHeader>

          <DialogFooter className="flex gap-2 justify-end">
            {isFirst && (
              <>
                <Button variant="outline" onClick={handleExit}>
                  Exit
                </Button>
                <Button onClick={handleRelogin}>Re-login</Button>
              </>
            )}

            {isSecond && <Button onClick={handleExit}>Exit</Button>}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
};

export default SessionDialogProvider;
