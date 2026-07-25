// =============================================================================
// MAPNET SCOLAIRE — Client HTTP typé, résilient (timeout + erreurs typées)
// Contacte la Gateway Go hexagonale (reverse-proxy vers les microservices).
// =============================================================================

import type { ApiResponse } from "@/types";

const GATEWAY_URL =
  process.env.NEXT_PUBLIC_GATEWAY_URL || "http://localhost:8081";

export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

const DEFAULT_TIMEOUT_MS = 10_000;

export async function fetchApi<T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> {
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), DEFAULT_TIMEOUT_MS);

  try {
    const response = await fetch(`${GATEWAY_URL}${endpoint}`, {
      ...options,
      signal: controller.signal,
      headers: {
        "Content-Type": "application/json",
        ...options.headers,
      },
      cache: "no-store",
    });

    clearTimeout(timeoutId);

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new ApiError(
        errorData?.error?.code || "HTTP_ERROR",
        errorData?.error?.message || `Erreur HTTP ${response.status}`,
        response.status,
      );
    }

    const payload = (await response.json()) as ApiResponse<T>;

    // Contrat enveloppé { success, data, error }
    if (payload && typeof payload === "object" && "success" in payload) {
      if (!payload.success) {
        throw new ApiError(
          payload.error?.code || "BUSINESS_ERROR",
          payload.error?.message || "Une erreur métier est survenue",
          400,
        );
      }
      return payload.data;
    }

    // Fallback: réponse brute (rétro-compatibilité)
    return payload as unknown as T;
  } catch (err: unknown) {
    clearTimeout(timeoutId);
    if (err instanceof ApiError) throw err;
    if ((err as Error).name === "AbortError") {
      throw new ApiError("TIMEOUT", "Le serveur ne répond pas (Timeout)", 504);
    }
    throw new ApiError(
      "NETWORK_ERROR",
      "Impossible de contacter la Gateway API",
      503,
    );
  }
}

export const api = {
  get: <T>(endpoint: string) => fetchApi<T>(endpoint, { method: "GET" }),
  post: <T>(endpoint: string, body: unknown) =>
    fetchApi<T>(endpoint, { method: "POST", body: JSON.stringify(body) }),
};
