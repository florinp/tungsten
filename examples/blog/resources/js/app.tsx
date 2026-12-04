import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        // The panel's accent, so a page loading doesn't read as an error.
        color: 'var(--primary)',
    },
});
