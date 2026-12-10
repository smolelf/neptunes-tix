import axios from 'axios';
import Cookies from 'js-cookie';

// Point this to your local Go server port
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'https://neptunes-tix.onrender.com';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Automatically inject the token into every request
apiClient.interceptors.request.use(
  (config) => {
    const token = Cookies.get('adminToken');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

export default apiClient;