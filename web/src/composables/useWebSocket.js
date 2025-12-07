export function useWebSocket() {
    const on = (event, callback) => {
        // Mock realtime updates
        return () => { } // unsubscribe mock
    }
    return { on }
}
