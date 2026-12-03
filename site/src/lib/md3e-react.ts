// React 19 sets a property on a custom element when that property exists on
// its prototype. Several md3e-web components expose attribute-backed getters
// without setters (variant, size, shape, ...), and assigning to those getters
// throws. Give every getter-only property a setter that writes the matching
// attribute, which is what the components observe.
const tags = ['md-button', 'md-card', 'md-tabs', 'md-segmented-button', 'md-icon-button', 'md-chip']

function kebab(name: string) {
  return name.replace(/[A-Z]/g, (letter) => `-${letter.toLowerCase()}`)
}

export function bridgeMd3eForReact() {
  for (const tag of tags) {
    const proto = customElements.get(tag)?.prototype
    if (!proto) continue
    for (const name of Object.getOwnPropertyNames(proto)) {
      if (name === 'constructor') continue
      const descriptor = Object.getOwnPropertyDescriptor(proto, name)
      if (!descriptor?.get || descriptor.set) continue
      const attribute = kebab(name)
      Object.defineProperty(proto, name, {
        configurable: true,
        enumerable: descriptor.enumerable,
        get: descriptor.get,
        set(value: unknown) {
          if (value == null || value === false) this.removeAttribute(attribute)
          else this.setAttribute(attribute, value === true ? '' : String(value))
        },
      })
    }
  }
}
