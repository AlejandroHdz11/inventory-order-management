import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests if available
apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('adminToken');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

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
