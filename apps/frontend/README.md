# Groundwork Frontend

A React 19, Vite 7, and TypeScript frontend application for Groundwork, wired to shared OpenAPI contracts, Zod schemas, Clerk authentication, and Tailwind CSS v4.

## Project Structure

```
apps/frontend/
├── src/
│   ├── api/                 # @ts-rest/core + Axios client with Clerk auth retry
│   ├── config/              # Environment variable validation (env.ts)
│   ├── lib/                 # Shared UI/utility helpers
│   ├── App.tsx              # Root application component
│   ├── main.tsx             # React entry point
│   ├── index.css            # Tailwind CSS entry point
│   └── vite-env.d.ts        # Vite type definitions
├── index.html               # HTML entry point
├── package.json             # Package scripts and dependencies
└── vite.config.ts           # Vite configuration
```

## Features & Tech Stack

### Core Framework
- **React 19** with **Vite 7** and **TypeScript 5.8**
- **React Router v7**: Client-side routing

### Styling & UI
- **Tailwind CSS v4** (`@tailwindcss/vite`)
- **Utilities**: `class-variance-authority`, `clsx`, `tailwind-merge`, `tw-animate-css`
- **Icons & Notifications**: `lucide-react`, `sonner`

### Data Fetching & Contracts
- **TanStack Query v5** with DevTools
- **Axios** + **`@ts-rest/core`** consuming `@boilerplate/openapi` and `@boilerplate/zod`

### Forms & Validation
- **React Hook Form** with `@hookform/resolvers`
- **Zod v4** schema validation

### Authentication
- **Clerk** (`@clerk/clerk-react`) for user authentication and JWT session tokens

### Tooling
- **ESLint 9** with React Hooks & React Refresh plugins
- **Prettier 3** with `@trivago/prettier-plugin-sort-imports`

## Getting Started

### Prerequisites
- Node.js 22+
- Bun 1.2+

### Installation

1. From the monorepo root, install dependencies:
```bash
bun install
```

2. Build shared packages (the dev server waits for `packages/openapi/dist/index.js`):
```bash
bun build
```

3. Configure your frontend environment variables in `.env.local`:
- `VITE_CLERK_PUBLISHABLE_KEY` — Clerk publishable key (required)
- `VITE_API_URL` — Backend API base URL (defaults to `http://localhost:3000`)
- `VITE_ENV` — `local` | `development` | `production` (defaults to `local`)

4. Start the development server:
```bash
# From monorepo root
bun dev

# Or only the frontend
cd apps/frontend
bun run dev
```

## Available Scripts

```bash
bun run dev           # Wait for OpenAPI package build, then start Vite dev server
bun run build         # Install deps, typecheck, and build with Vite
bun run preview       # Preview the production build locally
bun run typecheck     # Run TypeScript type checking
bun run lint          # Lint src/ with ESLint
bun run lint:fix      # Auto-fix ESLint issues
bun run format        # Check formatting with Prettier
bun run format:fix    # Format files with Prettier
bun run clean         # Remove build caches and node_modules
```

## API Client

`useApiClient` in `src/api/index.ts` initializes a typed `@ts-rest/core` client backed by Axios:
- Reads contracts from `@boilerplate/openapi/contracts`
- Attaches the Clerk Bearer token using the `"custom"` JWT template
- Automatically retries `401` responses up to 2 times
- Supports blob responses via `{ isBlob: true }`

## License

See the parent project's `LICENSE` file.
