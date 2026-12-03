import type { DetailedHTMLProps, HTMLAttributes } from 'react'

type HostProps = DetailedHTMLProps<HTMLAttributes<HTMLElement>, HTMLElement>

type MdButtonProps = HostProps & {
  variant?: 'filled' | 'elevated' | 'tonal' | 'outlined' | 'text'
  size?: 'xs' | 's' | 'm' | 'l' | 'xl'
  shape?: 'round' | 'square'
  icon?: string
  'trailing-icon'?: string
  href?: string
  target?: string
  disabled?: boolean
  toggle?: boolean
  selected?: boolean
  type?: string
}

type MdCardProps = HostProps & {
  variant?: 'filled' | 'elevated' | 'outlined'
  interactive?: boolean
  disabled?: boolean
  href?: string
}

type MdChipProps = HostProps & {
  variant?: 'assist' | 'filter' | 'input' | 'suggestion'
  label?: string
  icon?: string
  'trailing-icon'?: string
  selected?: boolean
  disabled?: boolean
  elevated?: boolean
  expressive?: boolean
}

type MdIconButtonProps = HostProps & {
  variant?: 'standard' | 'filled' | 'tonal' | 'outlined'
  size?: 'xs' | 's' | 'm' | 'l' | 'xl'
  icon?: string
  href?: string
  target?: string
  disabled?: boolean
}

type MdSegmentedButtonProps = HostProps & {
  items?: string
  'selected-index'?: number
  'multi-select'?: boolean
  disabled?: boolean
  space?: number
}

type MdTabsProps = HostProps & {
  variant?: 'primary' | 'secondary'
  scrollable?: boolean
  'min-tab-width'?: number
  'container-color'?: string
  'content-color'?: string
  'selected-content-color'?: string
  'unselected-content-color'?: string
}

declare module 'react' {
  namespace JSX {
    interface IntrinsicElements {
      'md-button': MdButtonProps
      'md-card': MdCardProps
      'md-chip': MdChipProps
      'md-icon-button': MdIconButtonProps
      'md-segmented-button': MdSegmentedButtonProps
      'md-tabs': MdTabsProps
      'md-divider': HostProps
    }
  }
}
