// Currency-dependent views mount once the household settings are ready.
let codes: { currency: string; country: string } | undefined;
export const hasHousehold = (): boolean => codes !== undefined;
export const setHousehold = (currency: string, country: string): void => {
  codes = { currency, country };
};
export const household = () => {
  if (!codes) throw new Error("Household settings have not loaded");
  return codes;
};
export const baseCurrency = (): string => household().currency;
