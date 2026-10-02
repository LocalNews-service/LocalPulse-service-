/** Trasy paneli CMS — bez niebieskiego motywu publicznego. */
export function isCmsRoute(pathname: string): boolean {
  return /^\/(user|editor)(\/|$)/.test(pathname);
}
