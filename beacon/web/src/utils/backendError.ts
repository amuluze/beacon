interface ErrorPayload {
    err?: string
    msg?: string
}

/**
 * Extract the backend message from an Axios response or rejected response
 * object; falls back to Error.message / String(cause) for transport failures.
 */
export function extractBackendError(cause: unknown): string {
    const candidate = cause as {
        data?: ErrorPayload
        response?: { data?: ErrorPayload }
    } | null | undefined
    const data = candidate?.response?.data ?? candidate?.data
    const message = data?.err || data?.msg
    if (message)
        return message
    if (cause instanceof Error)
        return cause.message
    return cause === undefined || cause === null ? '' : String(cause)
}
