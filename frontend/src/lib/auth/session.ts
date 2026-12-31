import "server-only";

import { cookies, headers } from "next/headers";
import { redirect } from "next/navigation";
import { cache } from "react";

import { ApiError } from "@/lib/api/errors";
import { serverFetch } from "@/lib/api/server";

import { ADMIN_LOGIN, STUDENT_HOME, STUDENT_LOGIN } from "./navigation";
import { SESSION_COOKIE, type User, type UserResponse } from "./types";

/** Pengguna login atau null. Membaca cookies() → panggil di dalam <Suspense>. */
export const getCurrentUser = cache(async (): Promise<User | null> => {
  if (!(await cookies()).has(SESSION_COOKIE)) return null;
  try {
    const res = await serverFetch<UserResponse>("/auth/me");
    return { ...res.user, premium: res.premium };
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return null;
    throw err;
  }
});

async function loginURL(base: string): Promise<string> {
  const path = (await headers()).get("x-mathsmp-path");
  return path ? `${base}?next=${encodeURIComponent(path)}` : base;
}

export async function requireUser(): Promise<User> {
  return (await getCurrentUser()) ?? redirect(await loginURL(STUDENT_LOGIN));
}

export async function requireAdmin(): Promise<User> {
  const user = (await getCurrentUser()) ?? redirect(await loginURL(ADMIN_LOGIN));
  if (user.role !== "ADMIN") redirect(STUDENT_HOME);
  return user;
}
