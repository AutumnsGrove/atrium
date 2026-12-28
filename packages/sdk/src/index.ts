/**
 * The interface every app uses to talk to Atrium. A draft: types only, no implementation yet.
 *
 * Bespoke apps get it directly. External apps, framed in a window, will get the same calls sent as
 * messages, and only the ones their config grants.
 */
export interface Atrium {
  window: {
    setTitle(title: string): void;
  };
  notify(message: string): void;
  files: {
    /** Resolves to null when the user cancels. */
    pick(options?: { type?: string }): Promise<AtriumFile | null>;
    save(file: AtriumFile): Promise<void>;
  };
  settings: {
    get(key: string): Promise<unknown>;
    set(key: string, value: unknown): Promise<void>;
  };
}

export interface AtriumFile {
  path: string;
  type: string;
  content: string;
}
