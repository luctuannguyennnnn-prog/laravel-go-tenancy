import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";

const site = process.env.SITE_URL || "https://martinshaw.github.io";
const base = process.env.BASE_PATH || "/laravel-go-tenancy";

export default defineConfig({
  site,
  base,
  trailingSlash: "always",
  integrations: [sitemap()],
  build: {
    format: "directory",
  },
});
