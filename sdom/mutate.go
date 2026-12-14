package sdom

import (
	"errors"
	"fmt"
)

// CRC: crc-MutationWindow.md | R55
// ErrPoisoned is returned by every operation on a document whose mutation failed.
// There is no reset: recovery is to re-parse, because a poisoned document means a
// bug in the code that wrote to it.
var ErrPoisoned = errors.New("sdom: document is poisoned by a failed mutation; re-parse it")

// CRC: crc-MutationWindow.md | R47
// ErrNotMutating is returned by a structural edit attempted outside a mutation
// window, where nothing would rebuild the indices it invalidates.
var ErrNotMutating = errors.New("sdom: structural edits require an open mutation window")

// CRC: crc-MutationWindow.md | R49
// inMutation is the typed sentinel every guarded read panics with. Mutate
// converts it to an error; anything else panicking is re-raised untouched.
type inMutation struct{ op string }

func (e inMutation) Error() string {
	return "sdom: " + e.op + " is not available inside a mutation window"
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#1.4.3 | R49
func (d *Doc) guard(op string) {
	if d.mutating {
		panic(inMutation{op: op})
	}
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#1 | R47, R48, R50, R51, R52, R53, R54, R55, R56
//
// Mutate brackets a set of edits. Inside f, edits are direct: a content write
// changes the node, a structural change changes the node sequence, and nothing is
// queued or deferred. What makes the document never observably half-edited is not
// deferral but the guard — every index-backed read refuses while the window is
// open.
//
// Resolve your targets before you enter. Navigation is legal outside, and a node
// reference survives whatever the mutation does; a position would not.
//
// A nested call is a pass-through, so the window belongs to the outermost call.
// The state is saved and restored rather than counted.
//
// There is no rollback. Edits landed as they were made, so there is nothing to
// restore to, and a partial restore would produce a plausible wrong state rather
// than an obvious one. An error or a panic escaping f poisons the document: both
// mean something the caller could not or did not handle got out, so what was
// applied by then is unknown. A caller that can handle a failure handles it
// inside f rather than propagating it.
//
// There is no operation log, no queued plan, no transaction and no undo — and
// none of them is prevented. This window is the seam a later layer would attach
// one to, and edits keyed by node identity rather than position are already the
// primitive such a system needs.
func (d *Doc) Mutate(f func() error) (err error) {
	if d.poisoned {
		return ErrPoisoned
	}
	if d.mutating {
		return f() // nested: a pass-through
	}
	d.mutating = true
	defer func() {
		d.mutating = false
		if r := recover(); r != nil {
			d.poisoned = true
			s, ok := r.(inMutation)
			if !ok {
				panic(r) // a foreign panic keeps its value and its stack
			}
			err = s
			return
		}
		if err != nil {
			d.poisoned = true
			return
		}
		if rerr := d.rebuild(); rerr != nil {
			d.poisoned = true
			err = rerr
		}
	}()
	return f()
}

// editable reports whether a structural edit may proceed.
func (d *Doc) editable() error {
	if d.poisoned {
		return ErrPoisoned
	}
	if !d.mutating {
		return ErrNotMutating
	}
	return nil
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#2 | R31, R32, R33
//
// Merge joins two adjacent nodes into one. It is a Doc method because it changes
// node membership.
//
// Adjacency is checked from the two locations when both operands are faithful —
// their offsets and lengths prove it at the call site, with no lookup. Otherwise
// it is not checked: an altered node's offset is historical while its length is
// current, so the arithmetic proves nothing about it, and carrying adjacency past
// that point would mean tracking it through the mutation. The requirement still
// holds there; only the check is absent.
//
// The merged location is faithful only if both operands are, and takes the first
// operand's offset when it has one and the second's otherwise.
func (d *Doc) Merge(a, b Node) (Node, error) {
	if err := d.editable(); err != nil {
		return nil, err
	}
	ta, oka := a.(*Text)
	tb, okb := b.(*Text)
	if !oka || !okb {
		return nil, fmt.Errorf("sdom: Merge is defined for *Text, got %T and %T", a, b)
	}
	la, lb := ta.Location(), tb.Location()
	if la.Faithful() && lb.Faithful() && la.Offset()+la.Length() != lb.Offset() {
		return nil, fmt.Errorf("sdom: Merge: %d+%d is not adjacent to %d",
			la.Offset(), la.Length(), lb.Offset())
	}
	l := d.editing()
	ea := l.at[a]
	if ea == nil {
		return nil, errors.New("sdom: Merge: first node is not in this document")
	}
	if ea.next == nil || ea.next.n != b {
		return nil, errors.New("sdom: Merge: nodes are not adjacent in this document")
	}
	// R120: when both operands are faithful the merged text is already a
	// contiguous span of the document's source, so slice it rather than building a
	// new string. When either is altered its bytes are not in the source at all and
	// a new string is unavoidable. Which path ran is not observable in the result.
	text := ta.text + tb.text
	if la.Faithful() && lb.Faithful() {
		text = d.source[la.Offset() : lb.Offset()+lb.Length()]
	}
	merged := &Text{text: text, loc: mergeLocs(la, lb)}
	l.unlink(ea.next)
	l.set(ea, merged)
	d.dirty = true
	return merged, nil
}

// CRC: crc-MutationWindow.md | R30, R32
//
// Split divides a node's span in two at at, an offset relative to the node's own
// start. Both halves keep the provenance of the part of the source they now
// cover; bytes and provenance do not move, only the boundary between them.
//
// A zero-length half is allowed: it is an insertion point a tool can later write
// into without moving its neighbours.
func (d *Doc) Split(n Node, at int) (Node, Node, error) {
	if err := d.editable(); err != nil {
		return nil, nil, err
	}
	t, ok := n.(*Text)
	if !ok {
		return nil, nil, fmt.Errorf("sdom: Split is defined for *Text, got %T", n)
	}
	if at < 0 || at > len(t.text) {
		return nil, nil, fmt.Errorf("sdom: Split at %d is outside a node of %d bytes", at, len(t.text))
	}
	l := d.editing()
	e := l.at[n]
	if e == nil {
		return nil, nil, errors.New("sdom: Split: node is not in this document")
	}
	ll, rl := splitLoc(t.Location(), at)
	left := &Text{text: t.text[:at], loc: ll}
	right := &Text{text: t.text[at:], loc: rl}
	l.set(e, left)
	l.linkBefore(e.next, right)
	d.dirty = true
	return left, right, nil
}

// CRC: crc-MutationWindow.md | Seq: seq-declare.md#2.2 | R125
//
// Replace swaps one node for another, keeping its position. Membership changes —
// the array now holds a different node identity at that index — so it bumps the
// generation and needs the window like Split, Merge and Remove.
//
// It is what turns a split-off *Text into a typed node, which is the one
// structural verb re-granulation did not already provide. It is a Doc method
// because Go does not permit one to be declared from another package: a schema
// outside sdom could not add it however much it is the schema's operation.
//
// The replacement's bytes are not checked against the original's. A node that
// renders differently is an ordinary content change, and the same is true of
// SetText; stating the rule is enough.
func (d *Doc) Replace(old, new Node) error {
	if err := d.editable(); err != nil {
		return err
	}
	l := d.editing()
	e := l.at[old]
	if e == nil {
		return errors.New("sdom: Replace: node is not in this document")
	}
	l.set(e, new)
	d.dirty = true
	return nil
}

// CRC: crc-MutationWindow.md | R32, R43, R257
//
// Insert places n before an existing node, or at the end when before is nil. It is
// the third membership verb beside Replace and Remove, and the one a schema that
// mints whole entries needs: a new entry is a synthetic node with no origin, which
// oneParse admits into any document. Membership changes, so it needs a window and
// bumps the generation.
func (d *Doc) Insert(before, n Node) error {
	if err := d.editable(); err != nil {
		return err
	}
	l := d.editing()
	var at *elem // nil: the end
	if before != nil {
		if at = l.at[before]; at == nil {
			return errors.New("sdom: Insert: node is not in this document")
		}
	}
	l.linkBefore(at, n)
	d.dirty = true
	return nil
}

// CRC: crc-MutationWindow.md | R32, R43
//
// Remove drops a node from the document. Its bytes leave the render with it,
// which is the one injection that reaches a Render handing back retained source:
// that failure loses no bytes and breaks no round-trip, so only requiring the
// output to lack the node can see it.
func (d *Doc) Remove(n Node) error {
	if err := d.editable(); err != nil {
		return err
	}
	l := d.editing()
	e := l.at[n]
	if e == nil {
		return errors.New("sdom: Remove: node is not in this document")
	}
	l.unlink(e)
	d.dirty = true
	return nil
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#1.4.2 | R456
//
// editList is the node sequence while a window is editing it: a doubly linked
// list, with each node's element found through at. An edit finds its node in the
// map and relinks its neighbours, so it costs the same however large the document
// is — where a slice would scan for the node and shift everything after it.
//
// It is a representation, not a deferral: every edit lands in it when made. The
// guard is what makes the representation unobservable.
type editList struct {
	head, tail *elem
	at         map[Node]*elem
	n          int
}

type elem struct {
	n          Node
	prev, next *elem
}

// set puts n in e's place.
func (l *editList) set(e *elem, n Node) {
	delete(l.at, e.n)
	e.n = n
	l.at[n] = e
}

// linkBefore places n before e, or at the end when e is nil.
func (l *editList) linkBefore(e *elem, n Node) {
	ne := &elem{n: n, next: e}
	if e == nil {
		ne.prev = l.tail
		l.tail = ne
	} else {
		ne.prev = e.prev
		e.prev = ne
	}
	if ne.prev == nil {
		l.head = ne
	} else {
		ne.prev.next = ne
	}
	l.at[n] = ne
	l.n++
}

// unlink drops e from the list.
func (l *editList) unlink(e *elem) {
	if e.prev == nil {
		l.head = e.next
	} else {
		e.prev.next = e.next
	}
	if e.next == nil {
		l.tail = e.prev
	} else {
		e.next.prev = e.prev
	}
	delete(l.at, e.n)
	l.n--
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#1.4.2 | R456
//
// editing returns the editing list, building it from the array on the first
// structural edit since the array was last assembled: one walk per run of edits.
func (d *Doc) editing() *editList {
	if d.list != nil {
		return d.list
	}
	l := &editList{at: make(map[Node]*elem, len(d.dom))}
	for _, n := range d.dom {
		l.linkBefore(nil, n)
	}
	d.walked += len(d.dom)
	d.list = l
	return l
}

// CRC: crc-MutationWindow.md | Seq: seq-mutate.md#1.4.4 | R456, R457
//
// assemble makes the array current again when the editing list is newer, into a
// fresh slice: a caller holding the old one keeps what it held.
func (d *Doc) assemble() {
	l := d.list
	if l == nil {
		return
	}
	dom := make([]Node, 0, l.n)
	for e := l.head; e != nil; e = e.next {
		dom = append(dom, e.n)
	}
	d.walked += l.n
	d.dom = dom
	d.list = nil
}
