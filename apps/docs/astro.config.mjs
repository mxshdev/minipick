import { defineConfig } from "astro/config";
import starlight from "@astrojs/starlight";

export default defineConfig({
  site: "https://mxshdev.github.io",
  base: "/minipick/",
  integrations: [
    starlight({
      title: "MiniPick",
      logo: { src: "../minipick/icon.png" },
      favicon: "/icon.png",
      description: "A library-first launcher for Miyoo Mini Plus.",
      customCss: ["./src/brand.css"],
      social: [{ icon: "github", label: "Source", href: "https://github.com/mxshdev/minipick" }],
      sidebar: [
        { label: "Getting started", items: ["install", "library", "gallery", "ru"] },
        { label: "Connected play", items: ["transfer", "online", "updates"] },
        { label: "Inside MiniPick", items: ["compare", "development", "recovery"] },
      ],
    }),
  ],
});
