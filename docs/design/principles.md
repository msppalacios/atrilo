# Design principles

For the app, the website and anything else Atrilo puts in front of people. Exact values for
the app are in [README.md](README.md).

## Philosophy

1. **The book comes first.** The interface is black and quiet. Color comes from the book.
2. **One language.** Every screen and page looks like part of the same thing.
3. **Show the real thing.** Real screens, real audio, real behavior. Nothing staged that the
   app does not do.
4. **Calm motion.** Things move because something is happening: a voice reads, a sound plays,
   a choice changes.
5. **Plain words.** Say what it does in as few words as possible.

## Color and light

- Black is `#000`. Text `#f1efeb`, muted `#99968f`, accent `#ff8a63`.
- The accent marks the word being read and the one thing that is on. It does not decorate.
- Atrilo's own light is orange. The website and anything that speaks for Atrilo use it.
- A book's light is made from its cover, with `web/src/lib/light.ts`. It is soft and blended,
  and fades into black.
- No balls, blobs, rounded shapes, ribbons or streak lines in any gradient.
- The flowing lines ("strings") belong to soundscapes.

## Type

- Bricolage Grotesque for headings, Literata for book text, Inter for everything else.
- Headings are big, tight and upright. No serif italics, no wide tracking, no stretched
  letters, no gradient text, no small label above a heading.

## Layout

- Few things on a screen, with a lot of room around them.
- Small covers, always with title and author as text.
- Glass only on things that float over other things: navigation, players, menus.
- Cards only for things that are cards, such as a share card. Lists are rows with a thin line.
- Navigation in the app is icons only, with accessible names.

## Motion

- Everything eases in and out. Nothing pops.
- One strong moment per view, not an effect on every block.
- With reduced motion, everything holds still and stays readable.

## Words

- Short and plain. Never call the app "it". Say "Mac" only on a Mac.
- Tell people what they can do. Leave out reasons.
- State limits next to the feature ("needs a chat model").
- Say when an online service may train on what is sent.

## Website

- The product is the picture: the app's screens, its light and its words. No stock
  illustrations, 3D figures or mascots.
- No invented numbers, user counts, logos or quotes.
- Every page works on a phone, with a keyboard and without WebGL.

## What to promote

Lead with what a reader gets, in this order: hear the books you own with the page following;
take it on a phone, also without a connection; free, with no subscription, books staying home.
Then character voices and asking the book. Setup and craft belong in the guides. Say early that
Atrilo runs on the reader's own computer or server.

## Not allowed

Rows of icon cards, big-number statistics, badge pills as decoration, emoji as icons, glowing
halos, hard offset shadows, numbered section labels, and anything that could sit on any other
product's page unchanged.
