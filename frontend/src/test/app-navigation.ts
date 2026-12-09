/** Generic SvelteKit `$app/navigation` stub for route tests (quiz, cube, …). */

export async function goto(_url?: string | URL): Promise<void> {}
export async function invalidate(_url?: string | URL | ((url: URL) => boolean)): Promise<void> {}
export async function invalidateAll(): Promise<void> {}
export async function preloadData(_href: string): Promise<void> {}
export async function preloadCode(_pathname: string): Promise<void> {}
export function beforeNavigate(_fn: unknown): void {}
export function afterNavigate(_fn: unknown): void {}
export function onNavigate(_fn: unknown): void {}
export function pushState(_url: string | URL, _state: object): void {}
export function replaceState(_url: string | URL, _state: object): void {}
