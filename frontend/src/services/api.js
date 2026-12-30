import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

const SESSION_KEY = 'session';
export const SESSION_ENDED = 'session-ended';

export const getSession = () => JSON.parse(localStorage.getItem(SESSION_KEY));
const saveSession = (session) => localStorage.setItem(SESSION_KEY, JSON.stringify(session));

const endSession = () => {
  localStorage.removeItem(SESSION_KEY);
  window.dispatchEvent(new Event(SESSION_ENDED));
};

apiClient.interceptors.request.use((config) => {
  const session = getSession();
  if (session) {
    config.headers.Authorization = `Bearer ${session.token}`;
  }
  return config;
});

// A token can be exchanged only once, so simultaneous requests share one renewal
let renewal = null;

const renewToken = (usedToken) => {
  // Another request or tab may already have renewed it
  const session = getSession();
  if (session && session.token !== usedToken) {
    return Promise.resolve();
  }
  if (!renewal) {
    renewal = axios
      .post(`${API_BASE_URL}/auth/refresh`, null, {
        headers: { Authorization: `Bearer ${usedToken}` },
      })
      .then((response) => saveSession(response.data.data))
      .finally(() => {
        renewal = null;
      });
  }
  return renewal;
};

apiClient.interceptors.response.use(undefined, async (error) => {
  const { config, response } = error;
  if (response?.status !== 401 || config.url === '/auth/login') {
    throw error;
  }

  if (response.data?.error === 'TOKEN_EXPIRED' && !config.retried) {
    const usedToken = config.headers.Authorization.replace('Bearer ', '');
    try {
      await renewToken(usedToken);
    } catch (renewError) {
      // Keep the session on network or server errors, and if another tab renewed it
      if (renewError.response?.status === 401 && getSession()?.token === usedToken) {
        endSession();
      }
      throw error;
    }
    return apiClient({ ...config, retried: true });
  }

  endSession();
  throw error;
});

export const authService = {
  login: async (username, password) => {
    const response = await apiClient.post('/auth/login', { username, password });
    saveSession(response.data.data);
    return response.data.data;
  },
  logout: async () => {
    try {
      await apiClient.post('/auth/logout');
    } finally {
      endSession();
    }
  },
};

export const productService = {
  getAll: () => apiClient.get('/products'),
  getAvailable: () => apiClient.get('/products/available'),
  create: (data) => apiClient.post('/admin/products', data),
};

export const orderService = {
  create: (data) => apiClient.post('/orders', data),
  getByEmail: (email) => apiClient.get(`/orders/email/${email}`),
  getAll: () => apiClient.get('/admin/orders'),
};

export default apiClient;
