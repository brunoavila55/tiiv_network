import { useTheme } from '../lib/theme'
import { cx } from './ui'

/** Original logo files, light or dark version according to the theme. */
export function Logo({ size = 32, className }) {
  const theme = useTheme()
  return <img src={`/brand/tiiv_logo_dragon_${theme === 'dark' ? 'dark' : 'light'}.svg`} alt="" width={size} height={size} className={cx('shrink-0', className)} />
}
