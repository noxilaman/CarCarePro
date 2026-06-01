---
name: Automotive Service SaaS
description: Calm operational interface for multi-branch automotive service teams.
colors:
  ink: "#121826"
  panel: "#f7f8fb"
  surface: "#ffffff"
  line: "#d8dde8"
  accent: "#0f766e"
  signal: "#c2410c"
typography:
  title:
    fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "1.875rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "normal"
  body:
    fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: "normal"
  label:
    fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1.4
    letterSpacing: "normal"
rounded:
  md: "6px"
  lg: "8px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.surface}"
    rounded: "{rounded.md}"
    padding: "8px 16px"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "8px 16px"
  card:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "20px"
---

# Design System: Automotive Service SaaS

## 1. Overview

**Creative North Star: "The Service Control Desk"**

The interface should feel like a reliable operating surface for a busy automotive service business: calm, readable, and built for repeated use. It uses restrained color, familiar navigation, and clear separation between sidebar, content, and status areas.

This system rejects generic SaaS landing-page spectacle, decorative dashboards, and garage-themed novelty. It should look trustworthy enough for owners and branch managers while staying simple enough for front-desk staff and technicians.

**Key Characteristics:**

- Restrained product UI with one primary accent.
- Light surfaces with clear ink and low-noise dividers.
- Compact navigation and dashboard panels.
- Standard controls over custom affordances.
- Status clarity before decoration.

## 2. Colors

The palette is restrained and operational: deep ink, cool off-white surfaces, soft dividers, one teal action accent, and one amber signal color.

### Primary

- **Operational Teal**: The primary action and selection color. Use it for main actions, active route indicators, and focused operational emphasis.

### Secondary

- **Service Signal**: The warning or attention color. Use sparingly for states that need human attention, not for decoration.

### Neutral

- **Deep Ink**: Primary text and high-contrast UI labels.
- **Panel White**: Main app background and quiet section surfaces.
- **Surface White**: Cards, sidebars, and foreground panels.
- **Soft Line**: Borders and separators.

### Named Rules

**The One Accent Rule.** Operational Teal is the only primary action color. Do not introduce extra action hues without a product reason.

**The Signal Is Earned Rule.** Service Signal appears only for warning, attention, or priority state. It is not a decorative accent.

## 3. Typography

**Display Font:** system-ui stack
**Body Font:** system-ui stack
**Label/Mono Font:** system-ui stack

**Character:** Familiar, compact, and readable. The product should feel like a daily work tool, not a brand campaign.

### Hierarchy

- **Display** (600, 2.25rem to 3rem, 1.1): Reserved for the landing shell only.
- **Headline** (600, 1.875rem, 1.2): Page titles and primary workspace headings.
- **Title** (600, 1.125rem, 1.3): Panel and sidebar titles.
- **Body** (400, 1rem, 1.5): Explanatory copy and page text. Keep prose near 65-75ch.
- **Label** (500, 0.875rem, 1.4): Navigation items, buttons, metadata, and compact UI labels.

### Named Rules

**The Work Surface Rule.** Do not use display typography for operational controls, dense panels, tables, or navigation.

## 4. Elevation

The system is flat by default and uses tonal separation rather than decorative shadows. Depth comes from background contrast, borders, spacing, and active states.

### Named Rules

**The Flat-By-Default Rule.** Cards and panels use borders, not soft drop shadows. Add elevation only when a real overlay, menu, modal, or toast needs to sit above the workspace.

## 5. Components

### Buttons

- **Shape:** Gently rectangular (6px radius).
- **Primary:** Operational Teal background with Surface White text and compact padding.
- **Hover / Focus:** Hover may darken the teal. Focus must show a visible ring or outline.
- **Secondary / Ghost:** Surface White with Deep Ink text and Soft Line border.

### Cards / Containers

- **Corner Style:** Soft but not pill-shaped (8px radius).
- **Background:** Surface White on Panel White.
- **Shadow Strategy:** Flat by default, using Soft Line borders.
- **Border:** One-pixel Soft Line border.
- **Internal Padding:** 20px for compact dashboard panels.

### Inputs / Fields

- **Style:** Surface White, Soft Line border, 6px radius, compact vertical rhythm.
- **Focus:** Teal focus ring or border shift.
- **Error / Disabled:** Error states use clear text plus state color. Disabled controls reduce contrast without becoming unreadable.

### Navigation

- **Style:** Left sidebar on desktop, collapsed or replaced by a mobile navigation pattern on small screens.
- **Typography:** Label weight, compact spacing, clear active state.
- **States:** Hover uses Panel White or a subtle tonal shift; active route should use Operational Teal sparingly.

## 6. Do's and Don'ts

### Do:

- **Do** make branch scope visible on operational screens.
- **Do** use Operational Teal for primary actions and active selection only.
- **Do** keep dashboard panels dense but readable.
- **Do** use standard app patterns for navigation, forms, lists, and settings.
- **Do** keep focus states visible for keyboard users.

### Don't:

- **Don't** make the app look like a generic SaaS landing template.
- **Don't** use loud gradients, novelty UI, decorative motion, or visual flourishes that do not help the task.
- **Don't** over-card the interface. Cards are for grouped operational information, not every sentence.
- **Don't** make the product feel like a consumer car marketplace or a garage-themed novelty interface.
- **Don't** use dark cockpit styling for the default operational app.
