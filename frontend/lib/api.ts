// Central API client
// Provides: ApiClient, ApiError, createApiClient, and default `api` instance

export type GetTokenFn = () => Promise<string | null> | string | null;

export class ApiError extends Error {
	status: number;
	data: unknown;
	constructor(message: string, status: number, data?: unknown) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.data = data;
	}
}

function buildUrl(base: string, path: string, params?: Record<string, unknown>) {
	const cleanedBase = base ? base.replace(/\/$/, '') : '';
	const cleanedPath = path.replace(/^\//, '');
	let url = cleanedPath.match(/^https?:\/\//) ? path : `${cleanedBase}/${cleanedPath}`;
	if (params && Object.keys(params).length) {
		const qp = new URLSearchParams();
		for (const k of Object.keys(params)) {
			const v = params[k] as unknown;
			if (v === undefined || v === null) continue;
			if (Array.isArray(v)) (v as unknown[]).forEach(x => qp.append(k, String(x)));
			else qp.append(k, String(v));
		}
		url += `?${qp.toString()}`;
	}
	return url;
}

export class ApiClient {
	baseUrl: string;
	getToken?: GetTokenFn;
	private _token?: string | null | undefined;

	constructor(opts?: { baseUrl?: string; getToken?: GetTokenFn }) {
		this.baseUrl = opts?.baseUrl ?? '';
		this.getToken = opts?.getToken;
		this._token = undefined;
	}

	setToken(token: string | null) {
		this._token = token;
	}

	private async resolveToken(): Promise<string | null> {
		if (this._token !== undefined) return this._token;
		if (!this.getToken) return null;
		try {
			const t = await this.getToken();
			this._token = t;
			return t;
		} catch (err) {
			console.error('Error resolving token', err);
			return null;
		}
	}

	async request<T = unknown>(path: string, init?: RequestInit & { params?: Record<string, unknown> }) {
		const { params, ...rest } = init ?? {};
		const url = buildUrl(this.baseUrl, path, params);

		// Check if API URL is configured
		if (!this.baseUrl) {
			console.warn('API base URL is not configured. Set NEXT_PUBLIC_API_URL environment variable.');
			throw new ApiError('API URL not configured', 0, { message: 'Backend API is not configured. Please set NEXT_PUBLIC_API_URL in your environment variables.' });
		}

		const headers = new Headers((rest.headers as HeadersInit) ?? {});
		if (!headers.has('Accept')) headers.set('Accept', 'application/json');
		if (rest.body && !(rest.body instanceof FormData) && !headers.has('Content-Type')) {
			headers.set('Content-Type', 'application/json');
		}

		const token = await this.resolveToken();
		if (token) headers.set('Authorization', `Bearer ${token}`);

		try {
			const res = await fetch(url, { ...rest, headers });
			const contentType = res.headers.get('content-type') || '';
			let data: unknown = null;
			if (contentType.includes('application/json')) {
				data = await res.json().catch(() => null);
			} else {
				data = await res.text().catch(() => null);
			}

			if (!res.ok) {
				// Only log 404 errors in development
				if (process.env.NODE_ENV === 'development' && res.status === 404) {
					console.warn(`API endpoint not found: ${url}`, { status: res.status, data });
				}
				throw new ApiError(res.statusText || `HTTP ${res.status}`, res.status, data);
			}

			return data as T;
		} catch (error) {
			// Handle network errors
			if (error instanceof TypeError && error.message.includes('fetch')) {
				console.error('Network error: Unable to reach API server. Is the backend running?', { url });
				throw new ApiError('Network error: Unable to reach API server', 0, {
					message: 'Unable to connect to the backend API. Please ensure the server is running.',
					url
				});
			}
			throw error;
		}
	}

	get<T = unknown>(path: string, params?: Record<string, unknown>, init?: RequestInit) {
		return this.request<T>(path, { ...init, method: 'GET', params });
	}

	post<T = unknown>(path: string, body?: unknown, init?: RequestInit) {
		const b = body instanceof FormData ? body : body !== undefined ? JSON.stringify(body) : undefined;
		return this.request<T>(path, { ...init, method: 'POST', body: b });
	}

	put<T = unknown>(path: string, body?: unknown, init?: RequestInit) {
		const b = body instanceof FormData ? body : body !== undefined ? JSON.stringify(body) : undefined;
		return this.request<T>(path, { ...init, method: 'PUT', body: b });
	}

	delete<T = unknown>(path: string, body?: unknown, init?: RequestInit) {
		const b = body instanceof FormData ? body : body !== undefined ? JSON.stringify(body) : undefined;
		return this.request<T>(path, { ...init, method: 'DELETE', body: b });
	}
}

export function createApiClient(opts?: { baseUrl?: string; getToken?: GetTokenFn }) {
	return new ApiClient(opts);
}

function defaultGetToken(): string | null {
	if (typeof window === 'undefined') return null;
	const match = document.cookie.split('; ').find(s => s.startsWith('token='));
	if (!match) return null;
	return decodeURIComponent(match.split('=')[1]);
}

const DEFAULT_BASE = process.env.NEXT_PUBLIC_API_URL ?? '';

export const api = new ApiClient({ baseUrl: DEFAULT_BASE, getToken: defaultGetToken });

export default api;

