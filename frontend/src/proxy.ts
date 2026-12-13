import { NextResponse, type NextRequest } from "next/server";

import { ADMIN_LOGIN, STUDENT_LOGIN } from "@/lib/auth/navigation";
import { SESSION_COOKIE } from "@/lib/auth/types";

/**
 * Route guard OPTIMISTIK (Next.js 16: proxy.ts, pengganti middleware.ts).
 *
 * - Tanpa cookie sesi → redirect HTTP langsung ke halaman login (dengan ?next=).
 * - Dengan cookie → diteruskan; validasi sesungguhnya (cookie valid? peran sesuai?)
 *   dilakukan layout server lewat requireUser/requireAdmin, karena proxy tidak boleh
 *   memanggil database/API di setiap request.
 * - Path saat ini diteruskan lewat header x-mathsmp-path agar layout bisa membuat ?next=.
 */
export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;
  const hasSession = request.cookies.has(SESSION_COOKIE);
  const isAdmin = pathname === "/admin" || pathname.startsWith("/admin/");

  if (pathname === ADMIN_LOGIN) {
    return NextResponse.next();
  }

  if (!hasSession) {
    const url = request.nextUrl.clone();
    url.pathname = isAdmin ? ADMIN_LOGIN : STUDENT_LOGIN;
    url.search = `?next=${encodeURIComponent(pathname + search)}`;
    return NextResponse.redirect(url);
  }

  const headers = new Headers(request.headers);
  headers.set("x-mathsmp-path", pathname + search);
  return NextResponse.next({ request: { headers } });
}

export const config = {
  matcher: [
    "/belajar/:path*",
    "/latihan/:path*",
    "/progres/:path*",
    "/akun/:path*",
    "/admin/:path*",
    "/admin",
  ],
};
