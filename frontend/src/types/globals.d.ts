declare module "animejs" {
  interface AnimeParams {
    targets?: unknown;
    opacity?: number | number[];
    translateX?: number | number[];
    translateY?: number | number[];
    scale?: number | number[];
    duration?: number;
    delay?: number;
    easing?: string;
    loop?: boolean;
    direction?: string;
  }

  interface AnimeInstance {
    play: () => void;
    pause: () => void;
  }

  interface AnimeStatic {
    (params: AnimeParams): AnimeInstance;
    stagger: (value: number, options?: { start?: number }) => number;
  }

  const anime: AnimeStatic;
  export default anime;
  export type { AnimeParams, AnimeInstance };
}

interface GoogleFcCallbackQueue {
  push: (entry: { CONSENT_API_READY: () => void }) => void;
}

interface Window {
  __tcfapi?: (command: string, version: number, callback: (data: unknown, success: boolean) => void) => void;
  googlefc?: { callbackQueue?: GoogleFcCallbackQueue };
}
