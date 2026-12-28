import axios from 'axios';

function camelize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(camelize);
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [
        key.replace(/_([a-z])/g, (_, letter: string) => letter.toUpperCase()),
        camelize(item),
      ])
    );
  }
  return value;
}

function snakeize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(snakeize);
  if (value && typeof value === 'object' && !(value instanceof Date)) {
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [
        key.replace(/[A-Z]/g, (letter) => `_${letter.toLowerCase()}`),
        snakeize(item),
      ])
    );
  }
  return value;
}

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

export function getApiErrorMessage(
  error: unknown,
  fallback: string
): string {
  if (!axios.isAxiosError(error)) return fallback;

  if (error.code === 'ECONNABORTED') {
    return 'Request timed out. Please check your connection and try again.';
  }

  if (!error.response) {
    return 'Unable to reach the server. Please make sure the backend API is running.';
  }

  if (error.response.status === 413) {
    return 'Uploaded photo is too large. Please choose a smaller image.';
  }

  const responseData: unknown = error.response.data;
  if (!responseData || typeof responseData !== 'object') {
    if (error.response.status === 404) {
      return 'API endpoint not found (404). If you recently updated the backend, restart the backend server.';
    }
    if (typeof responseData === 'string' && responseData.trim()) {
      return responseData.trim();
    }
    return fallback;
  }

  const payload = responseData as { error?: unknown; message?: unknown };
  if (typeof payload.error === 'string') return payload.error;
  if (payload.error && typeof payload.error === 'object' && 'message' in payload.error) {
    const errorObj = payload.error as { message?: unknown; details?: unknown };
    if (
      errorObj.message === 'The submitted data is invalid.' &&
      typeof errorObj.details === 'string' &&
      errorObj.details.trim()
    ) {
      return errorObj.details;
    }
    if (typeof errorObj.message === 'string') return errorObj.message;
  }
  if (typeof payload.message === 'string') return payload.message;

  return fallback;
}

// Request interceptor to add JWT token
api.interceptors.request.use(
  (config) => {
    const token = sessionStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    if (config.data && typeof config.data === 'object' && !(config.data instanceof FormData)) {
      config.data = snakeize(config.data);
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor for error handling
api.interceptors.response.use(
  (response) => {
    const body = camelize(response.data);
    if (body && typeof body === 'object' && 'success' in body) {
      const envelope = body as { data?: unknown; pagination?: unknown };
      response.data =
        envelope.pagination === undefined
          ? envelope.data
          : { data: envelope.data, pagination: envelope.pagination };
    } else {
      response.data = body;
    }
    return response;
  },
  (error) => {
    if (error.response?.status === 401) {
      // Token expired or invalid, clear auth and redirect
      sessionStorage.removeItem('token');
      sessionStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default api;
