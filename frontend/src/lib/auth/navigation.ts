import type { Role } from "./types";

export const STUDENT_HOME = "/belajar";
export const ADMIN_HOME = "/admin";
export const STUDENT_LOGIN = "/masuk";
export const ADMIN_LOGIN = "/admin/masuk";

export const homeFor = (role: Role): string => (role === "ADMIN" ? ADMIN_HOME : STUDENT_HOME);

/** Hanya path relatif; menolak "//host", "/\host", dan karakter kontrol (open redirect). */
function isSafePath(path: string): boolean {
  return path.startsWith("/") && !path.startsWith("//") && !/[\\\u0000-\u001f]/.test(path);
}

export function destinationAfterLogin(role: Role, next: string | null): string {
  if (!next || !isSafePath(next)) return homeFor(role);
  const adminPath = /^\/admin([/?#]|$)/.test(next);
  return adminPath === (role === "ADMIN") ? next : homeFor(role);
}
