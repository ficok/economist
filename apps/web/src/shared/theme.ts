import { Button, createTheme, Modal } from "@mantine/core"

export const theme = createTheme({
    fontFamily: 'Merriweather 24pt, serif',
    defaultRadius: 'md',
    colors: {
        economist: [  
            "#ebf8fd",
            "#dfebf0", "#bed4dd", "#9bbccb",
            "#7da8bb", "#6a9bb1", "#5e95ad",
            "#4d8198", "#43788f", "#2d647a"
        ],
    },
    primaryColor: 'economist',
    primaryShade: { dark: 7, light: 5 },

    components: {
        Button: Button.extend({
            defaultProps: { variant: 'filled', size: 'sm' }
        }),
        Modal: Modal.extend({
            styles: {
                title: {
                    fontWeight: 700,
                    fontSize: 'var(--mantine-font-size-xl)'
                }
            }
        })
    }
});