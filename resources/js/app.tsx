import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} | 想定問題集` : '想定問題集'),
    progress: {
        color: '#23408e',
    },
});
