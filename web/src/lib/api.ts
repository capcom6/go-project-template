const BASE = '/api/v1';

/** Extracts a human-readable message from an unknown throwable. */
export function errorMessage(error: unknown): string {
	if (error instanceof Error && error.message) return error.message;
	if (typeof error === 'string' && error) return error;
	return 'Unknown error';
}

function extractMessage(body: string): string {
	try {
		const parsed: unknown = JSON.parse(body);
		if (parsed !== null && typeof parsed === 'object' && 'message' in parsed) {
			const { message } = parsed as { message: unknown };
			if (typeof message === 'string' && message.trim() !== '') {
				return message;
			}
		}
	} catch {
		return '';
	}

	return '';
}

/**
 * Typed fetch wrapper for the JSON API. Sends cookies (credentials: 'include')
 * so cookie-based sessions work, surfaces the server's `message` field on
 * error, and resolves 204 No Content as undefined.
 */
export async function request<T>(path: string, options?: RequestInit): Promise<T> {
	const headers = new Headers(options?.headers);
	if (!headers.has('Content-Type')) {
		headers.set('Content-Type', 'application/json');
	}
	const res = await fetch(`${BASE}${path}`, {
		...options,
		credentials: options?.credentials ?? 'include',
		headers,
	});

	if (!res.ok) {
		let detail = '';
		try {
			detail = await res.text();
		} catch {}
		throw new Error(extractMessage(detail) || detail || `API error: ${res.status}`);
	}

	if (res.status === 204) {
		return undefined as T;
	}

	return res.json();
}
