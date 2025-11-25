import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

// This function can be marked `async` if using `await` inside
export async function proxy(request: NextRequest) {
  // return NextResponse.redirect(new URL('/home', request.url))
  const { nextUrl } = request;
  const pathname = nextUrl.pathname;
  const isPublic =
    pathname.startsWith("/sign-in") || pathname.startsWith("/sign-up");

  if (isPublic) {
    return NextResponse.next();
  }
  const cookiesStore = await cookies();
  const accessTokenCookies = cookiesStore.get("token");
  if (accessTokenCookies) {
    return NextResponse.next();
  }
}

export const config = {
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
