import { onBeforeUnmount, ref } from 'vue'

// Same breakpoint as the phone styles in the components' media queries.
const NARROW = '(max-width: 640px)'

// useNarrow tracks whether the page is in its phone layout, for the few
// choices CSS alone cannot make (form label placement, which views exist).
export function useNarrow() {
  const query = window.matchMedia(NARROW)
  const narrow = ref(query.matches)
  const update = (event: MediaQueryListEvent) => { narrow.value = event.matches }
  query.addEventListener('change', update)
  onBeforeUnmount(() => query.removeEventListener('change', update))
  return narrow
}
