# Pip frontend

SvelteKit UI for Pip.

## API URL and the Vite proxy

In `npm run dev`, Vite proxies `/api` and `/health` to the Go backend at `http://localhost:8080` (see `vite.config.ts`). Leave `VITE_API_URL` unset in development so the browser calls same-origin `/api/...` and the proxy forwards them.

Set `VITE_API_URL` at **build** time when the UI is not behind that proxy — for example a static host talking to a separate API origin. Do not include a trailing slash:

```sh
VITE_API_URL=https://api.example.com npm run build
```

The client prefixes paths such as `/api/v1/game/start`. A same-origin reverse proxy is the intended production setup; `VITE_API_URL` is the escape hatch.

# sv

Everything you need to build a Svelte project, powered by [`sv`](https://github.com/sveltejs/cli).

## Creating a project

If you're seeing this, you've probably already done this step. Congrats!

```sh
# create a new project
npx sv create my-app
```

To recreate this project with the same configuration:

```sh
# recreate this project
npx sv@0.17.0 create --template minimal --types ts --no-install frontend
```

## Developing

Once you've created a project and installed dependencies with `npm install` (or `pnpm install` or `yarn`), start a development server:

```sh
npm run dev

# or start the server and open the app in a new browser tab
npm run dev -- --open
```

## Building

To create a production version of your app:

```sh
npm run build
```

You can preview the production build with `npm run preview`.

> To deploy your app, you may need to install an [adapter](https://svelte.dev/docs/kit/adapters) for your target environment.
