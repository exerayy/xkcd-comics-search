/// <reference types="vite/client" />

import axios, { AxiosInstance, AxiosError } from 'axios';
import type {
    SearchResponse,
    WordsResponse,
    Message,
    UpdateStatusResponse,
    UpdateStatsResponse,
    PingResponse,
    LoginRequest,
    FavoritesResponse
} from '../types';

const API_BASE_URL = '';

class ApiClient {
    private client: AxiosInstance;

    constructor() {
        this.client = axios.create({
            baseURL: API_BASE_URL,
            headers: {
                'Content-Type': 'application/json'
            }
        });

        // Add interceptor for auth token
        this.client.interceptors.request.use((config) => {
            const token = localStorage.getItem('token');
            if (token) {
                config.headers.Authorization = `Token ${token}`;
            }
            return config;
        });

        // Add response interceptor for error handling
        this.client.interceptors.response.use(
            (response) => response,
            (error: AxiosError) => {
                if (error.response?.status === 401) {
                    localStorage.removeItem('token');
                    window.location.href = '/login';
                }
                return Promise.reject(error);
            }
        );
    }

    // Auth
    async login(credentials: LoginRequest): Promise<string> {
        const response = await this.client.post<string>('/api/login', credentials);
        return response.data;
    }

    async register(credentials: LoginRequest): Promise<Message> {
        try {
            const response = await this.client.post<Message>('/api/register', credentials);
            return response.data;
        } catch (error) {
            if (error instanceof AxiosError && error.response?.status === 409) {
                throw new Error('User already exists');
            }
            throw error;
        }
    }

    // Search
    async searchComics(phrase: string, limit?: string): Promise<SearchResponse> {
        const params = new URLSearchParams({ phrase });
        if (limit) params.append('limit', limit);

        const response = await this.client.get<SearchResponse>(`/api/search?${params}`);
        return response.data;
    }

    async searchComicsIndexed(phrase: string, limit?: string): Promise<SearchResponse> {
        const params = new URLSearchParams({ phrase });
        if (limit) params.append('limit', limit);

        const response = await this.client.get<SearchResponse>(`/api/isearch?${params}`);
        return response.data;
    }

    // Favorites
    async addToFavorites(comicId: number): Promise<Message> {
        const response = await this.client.post<Message>(`/api/favorites?id=${comicId}`);
        return response.data;
    }

    async removeFromFavorites(comicId: number): Promise<Message> {
        const response = await this.client.delete<Message>(`/api/favorites?id=${comicId}`);
        return response.data;
    }

    async getFavorites(): Promise<FavoritesResponse> {
        const response = await this.client.get<FavoritesResponse>('/api/favorites');
        return response.data;
    }

    // Words
    async normalizePhrase(phrase: string): Promise<WordsResponse> {
        const response = await this.client.get<WordsResponse>(`/api/words?phrase=${encodeURIComponent(phrase)}`);
        return response.data;
    }

    // Health
    async ping(): Promise<PingResponse> {
        const response = await this.client.get<PingResponse>('/api/ping');
        return response.data;
    }

    // Database operations (require auth)
    async updateDatabase(): Promise<Message> {
        const response = await this.client.post<Message>('/api/db/update');
        return response.data;
    }

    async getUpdateStatus(): Promise<UpdateStatusResponse> {
        const response = await this.client.get<UpdateStatusResponse>('/api/db/status');
        return response.data;
    }

    async getUpdateStats(): Promise<UpdateStatsResponse> {
        const response = await this.client.get<UpdateStatsResponse>('/api/db/stats');
        return response.data;
    }

    async dropDatabase(): Promise<Message> {
        const response = await this.client.delete<Message>('/api/db');
        return response.data;
    }
}

export const apiClient = new ApiClient();