export interface QorexEvmProvider {
  request: (args: { method: string; params?: unknown[] | object }) => Promise<unknown>;
  on?: (event: string, listener: (...args: unknown[]) => void) => void;
  removeListener?: (event: string, listener: (...args: unknown[]) => void) => void;
}

export interface QorexNativeKey {
  name: string;
  algo: string;
  pubKey: Uint8Array;
  address: Uint8Array;
  bech32Address: string;
  mldsaPubKey?: Uint8Array | string;
  pqcPubKey?: Uint8Array | string;
}

export interface QorexArbitrarySignature {
  pub_key?: { type: string; value: string };
  signature: string;
  mldsaSignature?: string;
  pqcSignature?: string;
}

export interface QorexNativeProvider {
  enable: (chainId: string) => Promise<void>;
  getKey: (chainId: string) => Promise<QorexNativeKey>;
  signArbitrary: (
    chainId: string,
    signer: string,
    data: string | Uint8Array
  ) => Promise<QorexArbitrarySignature>;
}

export interface QorexInjected {
  evm?: QorexEvmProvider;
  provider?: QorexEvmProvider;
  native?: QorexNativeProvider;
}

declare global {
  interface Window {
    qorex?: QorexInjected;
  }
}

export {};