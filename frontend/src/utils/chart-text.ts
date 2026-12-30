// IBM Plex Mono advances 0.6em a character, so the width of 12px chart text is arithmetic and needs no measuring.
const characterWidth = 7.2;

export const chartTextWidth = (text: string): number =>
  text.length * characterWidth;
