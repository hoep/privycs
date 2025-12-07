export const apiRequest = async (url) => {
    // Mock API responses for stats
    if (url.includes('/api/servers')) return [{}, {}, {}] // 3 servers
    if (url.includes('/api/v1/users')) return { users: [{}, {}, {}, {}, {}] } // 5 users
    return []
}
