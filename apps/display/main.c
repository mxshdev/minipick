// Thin SDL 1.2 bridge. The Go process owns all navigation and layout.
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#define _SDL_config_h
#define HAVE_STDINT_H 1
#define HAVE_LIBC 1
#define HAVE_STDDEF_H 1
#define HAVE_STDARG_H 1
#include "SDL.h"

extern int TTF_Init(void);
extern void *TTF_OpenFont(const char *, int);
extern SDL_Surface *TTF_RenderUTF8_Blended(void *, const char *, SDL_Color);
extern SDL_Surface *IMG_Load(const char *);
static void *fonts[48];
static SDL_Surface *screen;

// Reuse rasterized rows while scrolling. Skip large surfaces to bound memory.
static struct {
  char label[192];
  int height;
  unsigned color;
  SDL_Surface *pixels;
} cache[20];
static unsigned next_slot;

static void paint(char *line) {
  int x, y, w, h, n;
  unsigned rgb;
  if (sscanf(line + 1, "%d %d %d %d %x %n", &x, &y, &w, &h, &rgb, &n) != 5)
    return;
  SDL_Rect box = {x, y, w, h};
  SDL_Color c = {rgb >> 16, rgb >> 8, rgb, 0};
  if (*line == 'R') {
    SDL_FillRect(screen, &box, SDL_MapRGB(screen->format, c.r, c.g, c.b));
    return;
  }
  SDL_Surface *src = NULL;
  int retained = 0;
  if (*line == 'T' && h > 0 && h < 48) {
    for (unsigned i = 0; i < 20; i++) {
      if (cache[i].pixels && cache[i].height == h && cache[i].color == rgb &&
          !strcmp(cache[i].label, line + n)) {
        src = cache[i].pixels;
        retained = 1;
        break;
      }
    }
    if (!src) {
      if (!fonts[h])
        fonts[h] = TTF_OpenFont("/mnt/SDCARD/miyoo/app/wqy-microhei.ttc", h);
      if (fonts[h])
        src = TTF_RenderUTF8_Blended(fonts[h], line + n, c);
      size_t len = strlen(line + n);
      if (src && src->pitch * src->h <= 65536 && len < sizeof cache[0].label) {
        unsigned i = next_slot++ % 20;
        if (cache[i].pixels)
          SDL_FreeSurface(cache[i].pixels);
        memcpy(cache[i].label, line + n, len + 1);
        cache[i].height = h;
        cache[i].color = rgb;
        cache[i].pixels = src;
        retained = 1;
      }
    }
  } else if (*line == 'I') {
    src = IMG_Load(line + n);
    if (src) {
      double k = (double)w / src->w;
      if (k * src->h > h)
        k = (double)h / src->h;
      SDL_Surface *scaled =
          SDL_CreateRGBSurface(0, src->w * k, src->h * k, 32, 0, 0, 0, 0);
      if (!scaled) {
        SDL_FreeSurface(src);
        return;
      }
      SDL_Surface *converted = SDL_ConvertSurface(src, scaled->format, 0);
      SDL_FreeSurface(src);
      if (!converted) {
        SDL_FreeSurface(scaled);
        return;
      }
      SDL_SoftStretch(converted, NULL, scaled, NULL);
      SDL_FreeSurface(converted);
      src = scaled;
      box.x += (w - src->w) / 2;
      box.y += (h - src->h) / 2;
    }
  }
  if (src) {
    SDL_Rect clip = {0, 0, w, src->h};
    SDL_BlitSurface(src, &clip, screen, &box);
    if (!retained)
      SDL_FreeSurface(src);
  }
}

int main(void) {
  if (SDL_Init(SDL_INIT_VIDEO) < 0 || TTF_Init() < 0)
    return 1;
  atexit(SDL_Quit);
  screen = SDL_SetVideoMode(640, 480, 32, SDL_HWSURFACE);
  if (!screen)
    return 1;
  SDL_ShowCursor(0);
  SDL_EnableKeyRepeat(320, 95);
  char line[4096];
  int held = 0;
  while (fgets(line, sizeof line, stdin)) {
    line[strcspn(line, "\n")] = 0;
    if (*line != 'F') {
      paint(line);
      continue;
    }
    SDL_Flip(screen);
    SDL_Event e;
    while (SDL_WaitEvent(&e)) {
      if (e.type == SDL_QUIT)
        return 0;
      if (e.type == SDL_KEYUP) {
        held = 0;
        continue;
      }
      if (e.type != SDL_KEYDOWN)
        continue;
      int key = e.key.keysym.sym;
      if (held == key && (key < 273 || key > 276))
        continue;
      held = key;
      printf("%d\n", key);
      fflush(stdout);
      break;
    }
  }
  return 0;
}
