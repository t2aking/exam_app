export interface User {
    id: number;
    name: string;
    email: string;
}

export interface SharedProps {
    auth: { user: User | null };
    [key: string]: unknown;
}
