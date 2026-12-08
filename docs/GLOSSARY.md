# Calculator

A calculator whose keypad builds an expression and whose service evaluates it with exact arithmetic.

## Language

### Expressions

**Expression**:
Either a number or an operation applied to two expressions; what the user builds on the keypad
before pressing `=`.
_Avoid_: Formula, equation, node, tree

**Operation**:
What is applied to two operands: add, subtract, multiply, divide, power, root or percentage.
_Avoid_: Operator, function, command

**Operand**:
One of the two inputs of an operation, `a` (left on the display) or `b` (right); each operand is
itself an expression.
_Avoid_: Argument, parameter, input

**Arity**:
The number of operands an operation requires; every operation has arity two.

**Root**:
The operation `ᵃ√b`, the `a`-th root of `b`, for a whole degree `a` of 2 or more (`³√8 = 2`);
square root is the root of degree 2.
_Avoid_: Sqrt, radical

**Percentage**:
The operation `a % of b`, equal to `a × b / 100` (`15 % of 200 = 30`).
_Avoid_: Percent, percent change

### Outcomes

**Result**:
The decimal number the service returns for an expression it could evaluate.
_Avoid_: Answer, output, value

**Rounded result**:
A result that is not a terminating decimal (`1 ÷ 3`); it is shown with 10 significant digits, or as
the nearest integer from 10^10 up, while every terminating result is exact and shown in full.
_Avoid_: Inexact result, approximate result, float result

**Calculation error**:
Why an expression produced no result, with a stable code and a human-readable message.
_Avoid_: Math error, exception, failure

**Invalid request**:
A calculation error caused by what was sent: malformed data, a wrong field or operand, an unknown
operation, or an operand out of range.
_Avoid_: Bad input, validation error

**Uncomputable calculation**:
A calculation error for a well-formed expression whose math has no representable result, such as
division by zero or a result out of range.
_Avoid_: Math error, domain error
