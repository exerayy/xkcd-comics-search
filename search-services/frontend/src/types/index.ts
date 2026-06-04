export interface Comic {
    id: number;
    url: string;
    page_url: string;
    date: Date;
}

export interface SearchResponse {
    comics: Comic[];
    total: number;
}

export interface WordsResponse {
    words: string[];
    total: number;
}

export interface Message {
    status: string;
    message: string;
}

export interface UpdateStatusResponse {
    status: string;
}

export interface UpdateStatsResponse {
    words_total: number;
    words_unique: number;
    comics_fetched: number;
    comics_total: number;
}

export interface PingResponse {
    replies: Record<string, string>;
}

export interface LoginRequest {
    name: string;
    password: string;
}

export interface User {
    token: string;
    name?: string;
    role?: string;
}

export interface FavoritesResponse {
    comics: Comic[];
    total: number;
}