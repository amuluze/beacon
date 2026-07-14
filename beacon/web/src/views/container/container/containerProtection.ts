const protectedContainerNames = new Set(['beacon', 'beacon'])

export function isProtectedContainerName(containerName: string) {
    return protectedContainerNames.has(containerName)
}
