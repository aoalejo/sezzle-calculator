import type { Key } from '../calculator/tokens'

type KeySpec = { label: string; name: string; key: Key; className?: string }

const rows: KeySpec[][] = [
  [
    { label: '√', name: 'square root', key: { type: 'sqrt' } },
    { label: 'ˣ√', name: 'root', key: { type: 'operator', op: 'root' } },
    { label: '^', name: 'power', key: { type: 'operator', op: 'power' } },
    { label: '% of', name: 'percent of', key: { type: 'operator', op: 'percentage' } },
  ],
  [
    { label: 'C', name: 'clear', key: { type: 'clear' } },
    { label: '⌫', name: 'backspace', key: { type: 'backspace' } },
    { label: '±', name: 'toggle sign', key: { type: 'sign' } },
    { label: '÷', name: 'divide', key: { type: 'operator', op: 'divide' } },
  ],
  [
    { label: '7', name: '7', key: { type: 'digit', digit: '7' } },
    { label: '8', name: '8', key: { type: 'digit', digit: '8' } },
    { label: '9', name: '9', key: { type: 'digit', digit: '9' } },
    { label: '×', name: 'multiply', key: { type: 'operator', op: 'multiply' } },
  ],
  [
    { label: '4', name: '4', key: { type: 'digit', digit: '4' } },
    { label: '5', name: '5', key: { type: 'digit', digit: '5' } },
    { label: '6', name: '6', key: { type: 'digit', digit: '6' } },
    { label: '−', name: 'subtract', key: { type: 'operator', op: 'subtract' } },
  ],
  [
    { label: '1', name: '1', key: { type: 'digit', digit: '1' } },
    { label: '2', name: '2', key: { type: 'digit', digit: '2' } },
    { label: '3', name: '3', key: { type: 'digit', digit: '3' } },
    { label: '+', name: 'add', key: { type: 'operator', op: 'add' } },
  ],
  [
    { label: '0', name: '0', key: { type: 'digit', digit: '0' }, className: 'keypad-zero' },
    { label: '.', name: 'decimal point', key: { type: 'point' } },
    { label: '=', name: 'equals', key: { type: 'equals' } },
  ],
]

export function Keypad(props: { onKey: (key: Key) => void; pending: boolean }) {
  const { onKey, pending } = props

  return (
    <div className="keypad" role="group" aria-label="keypad">
      {rows.flat().map(({ label, name, key, className }) => {
        const blocked = pending && name !== 'clear'
        return (
          <button
            key={name}
            type="button"
            className={className}
            aria-label={name}
            aria-disabled={blocked ? 'true' : undefined}
            onMouseDown={(event) => event.preventDefault()}
            onClick={() => {
              if (!blocked) onKey(key)
            }}
          >
            {label}
          </button>
        )
      })}
    </div>
  )
}
