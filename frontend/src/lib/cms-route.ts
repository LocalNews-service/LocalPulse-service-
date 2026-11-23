export function isCmsRoute(pathname: string): boolean {
  return /^\/(user|editor)(\/|$)/.test(pathname);
}
