export function useAvatar() {
    const generateInitials = (firstName, lastName) => {
        return (
            (firstName?.charAt(0) || '') +
            (lastName?.charAt(0) || '')
        ).toUpperCase()
    }

    return {
        generateInitials
    }
}
