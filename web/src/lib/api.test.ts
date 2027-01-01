import assert from 'node:assert/strict';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { errorMessage, request } from './api.ts';

describe('errorMessage fallback', () => {
	it('falls back for unknown throwables', () => {
		assert.equal(errorMessage(new Error('detail')), 'detail');
		assert.equal(errorMessage('string error'), 'string error');
		assert.equal(errorMessage(undefined), 'Unknown error');
	});
});

function stubFetch(body: string, status: number) {
	const fetchMock = vi.fn().mockResolvedValue(
		new Response(status === 204 ? null : body, {
			status,
			headers: { 'Content-Type': 'application/json' },
		})
	);
	vi.stubGlobal('fetch', fetchMock);
	return fetchMock;
}

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('request error messages', () => {
	it('surfaces the server message instead of the raw JSON body', async () => {
		const fetchMock = stubFetch('{"message":"invalid input","code":400}', 400);

		await expect(request('/example')).rejects.toThrow(/^invalid input$/);
		expect(fetchMock).toHaveBeenCalledOnce();
	});

	it('falls back to the raw body when it is not a JSON error payload', async () => {
		stubFetch('upstream exploded', 502);

		await expect(request('/example')).rejects.toThrow('upstream exploded');
	});

	it('ignores a non-string message field', async () => {
		stubFetch('{"message":42,"code":500}', 500);

		await expect(request('/example')).rejects.toThrow('{"message":42,"code":500}');
	});

	it('falls back to a status line when the body is empty', async () => {
		stubFetch('', 502);

		await expect(request('/example')).rejects.toThrow('API error: 502');
	});
});

describe('request success', () => {
	it('resolves 204 No Content as undefined', async () => {
		stubFetch('', 204);

		await assert.doesNotReject(() => request<void>('/example', { method: 'DELETE' }));
	});

	it('prepends the API base path', async () => {
		const fetchMock = stubFetch('{"message":"ok"}', 200);

		await request('/example');

		expect(fetchMock).toHaveBeenCalledWith('/api/v1/example', expect.objectContaining({ credentials: 'include' }));
	});
});

describe('request headers', () => {
	it('preserves Headers instances and tuple arrays', async () => {
		const fetchMock = vi.fn().mockImplementation(async () =>
			new Response('{"message":"ok"}', { status: 200, headers: { 'Content-Type': 'application/json' } }));
		vi.stubGlobal('fetch', fetchMock);

		await request('/example', { headers: new Headers({ Authorization: 'Bearer token' }) });
		let sent = (fetchMock.mock.calls[0][1] as RequestInit).headers as Headers;
		expect(sent.get('authorization')).toBe('Bearer token');
		expect(sent.get('content-type')).toBe('application/json');

		await request('/example', { headers: [['Authorization', 'Bearer other']] });
		sent = (fetchMock.mock.calls[1][1] as RequestInit).headers as Headers;
		expect(sent.get('authorization')).toBe('Bearer other');
	});

	it('keeps a caller-provided Content-Type', async () => {
		const fetchMock = stubFetch('{"message":"ok"}', 200);

		await request('/example', { headers: { 'Content-Type': 'text/plain' } });

		const sent = (fetchMock.mock.calls[0][1] as RequestInit).headers as Headers;
		expect(sent.get('content-type')).toBe('text/plain');
	});
});
