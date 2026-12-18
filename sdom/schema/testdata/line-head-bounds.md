# Line heads bound inline groups

Each list item below leaves a marker open, and the next line head ends it.

## Strike
- **R1:** a ~~x
- **R2:** b ~~y
- **R3:** c

## Bold
- one **x
- two y** z

## Italic
- one *x
- two y* z

## Code span
- one `x
- two y` z

## Two-run span
- one ``x
- two y`` z

## Nested item
- one ~~x
  - two y~~ z

## Nested groups
- one **b ~~c
- two d~~ e** f

A paragraph leaving a **bold open
## Heading inside
and closed** here.

## Wrapped spans stay spans
- a **wrapped
  bold** end
- a ~~wrapped
  strike~~ end
- a `wrapped
  span` end
- a *wrapped line holding - a dash and a # hash
  mid-line* end

## A fence holds line heads

```
- not an item **x
## not a heading
```

- last **bold** item
