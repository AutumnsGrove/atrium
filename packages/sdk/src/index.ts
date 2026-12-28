/**
 * The interface every app uses to talk to the desktop. A draft: types only, no implementation yet.
 *
 * Bespoke apps get it directly. External apps, framed in a window, will get the same calls sent as
 * messages, and only the ones their config grants.
 */
export interface Desktop {
  window: {
    setTitle(title: string): void;
  };
  notify(message: string): void;
  files: {
    /** Resolves to null when the user cancels. */
    pick(options?: { type?: string }): Promise<DesktopFile | null>;
    save(file: DesktopFile): Promise<void>;
  };
  settings: {
    get(key: string): Promise<unknown>;
    set(key: string, value: unknown): Promise<void>;
  };
}

export interface DesktopFile {
  path: string;
  type: string;
  content: string;
}
