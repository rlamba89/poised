import { createTheme, type CSSVariablesResolver, type MantineColorsTuple } from "@mantine/core";

// Preopsis's teal (docs/brand/). Shade 7, #0f766e, is the logo's colour and the primary one:
// white text on it has a contrast ratio of about 5.5:1 (WCAG AA).
const brand: MantineColorsTuple = [
  "#f0fdfa", "#ccfbf1", "#99f6e4", "#5eead4", "#2dd4bf",
  "#14b8a6", "#0d9488", "#0f766e", "#115e59", "#134e4a",
];

/**
 * The darkest shade of each colour we write words in (S67, NFR-11: WCAG 2.2 AA).
 *
 * Mantine's light scheme writes a colour's words in **shade 6** — `c="red"`, a `variant="light"`
 * badge or alert, an outline button — and shade 6 is between 1.8:1 and 3.6:1 on white, where
 * normal text needs **4.5:1**. Every one of these is at least 6:1 on white and on the colour's own
 * pale background, and keeps its hue, so red still reads as red. A filled button's background
 * becomes the same ink, so the white words on it pass too.
 *
 * The journeys' axe-core check (e2e/axe.py) is what keeps this: it fails on a contrast fault.
 */
const ink: Record<string, string> = {
  red: "#b02525",
  orange: "#9a3412",
  yellow: "#854d0e",
  green: "#166534",
  teal: "#115e59",
  blue: "#1864ab",
  grape: "#862e9c",
  gray: "#495057", // grey 7, 8.2:1 on white: dark enough, and still reads as a quiet button
  brand: "#115e59",
};

export const theme = createTheme({
  colors: { brand },
  primaryColor: "brand",
  primaryShade: 7,
  components: {
    // Mantine's own close button has no name of its own, which is a critical axe fault on every
    // window (a screen reader reads "button"). One default covers every Modal in the app.
    Modal: { defaultProps: { closeButtonProps: { "aria-label": "Close" } } },
    Drawer: { defaultProps: { closeButtonProps: { "aria-label": "Close" } } },
    // Alert names its cross with a plain string, not a props object (passing one would land on the
    // DOM and log a React warning: the content library's journey watches the console).
    Alert: { defaultProps: { closeButtonLabel: "Close" } },
    // A link inside a paragraph must be told apart from the words round it by more than its colour
    // (WCAG 1.4.1): Mantine underlines a link only on hover, so every link is underlined now.
    Anchor: { defaultProps: { underline: "always" } },
    // Mantine's page arrows are icons with no name of their own, the same critical fault.
    Pagination: {
      defaultProps: {
        getControlProps: (control: "first" | "previous" | "last" | "next") => ({
          "aria-label": { first: "First page", previous: "Previous page", next: "Next page", last: "Last page" }[control],
        }),
      },
    },
  },
});

/**
 * The CSS variables Mantine's defaults don't make dark enough for WCAG 2.2 AA (S67).
 *
 * `--mantine-color-dimmed` is grey 6 (#868e96), 3.1:1 on white: fine for a large heading, short of
 * the 4.5:1 normal text needs, and it is the small grey line under half the cards in the app.
 * Grey 7 (#495057) is 8.2:1 and still reads as secondary. `--mantine-color-placeholder` is the
 * same grey inside a text box.
 *
 * `--mantine-color-error` is red 6, 3.28:1: the words under a wrong field, its border and the star
 * of a required one, on every form (S74). It takes the red we write every other word in.
 *
 * The app has no dark scheme, so `dark` is left alone.
 */
export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: {},
  light: {
    "--mantine-color-dimmed": "var(--mantine-color-gray-7)",
    "--mantine-color-placeholder": "var(--mantine-color-gray-7)",
    "--mantine-color-error": "var(--mantine-color-red-text)",
    ...Object.fromEntries(
      Object.entries(ink).flatMap(([name, hex]) => [
        [`--mantine-color-${name}-text`, hex],
        [`--mantine-color-${name}-light-color`, hex],
        [`--mantine-color-${name}-outline`, hex],
        // brand is the primary colour: its filled shade (7, #0f766e) already passes, and darkening
        // every button would change the whole app's look for nothing.
        ...(name === "brand" ? [] : [[`--mantine-color-${name}-filled`, hex]]),
      ]),
    ),
  },
  dark: {},
});
