'use strict';

const API_URL = '/labs/api';
const API_KEY = '123e4567-e89b-12d3-a456-426655440000';

async function apiRequest(path, options = {}) {
    const url = new URL(`${API_URL}${path}`, location.origin);
    url.searchParams.set('api_key', API_KEY);
    const response = await fetch(url, options);
    const data = await response.json();
    if (!response.ok || data.error) {
        throw new Error(data.error || `Ошибка HTTP: ${response.status}`);
    }
    return data;
}
