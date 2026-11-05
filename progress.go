package gallery

import (
	"context"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/tools"
)

// Timeline //

// Event is one entry of a timeline.
type Event struct {
	Title       string
	Description string
	// Actor is who did it ("Ana Silva", "Billing worker").
	Actor string
	At    time.Time
	Icon  *icon.Icon
	Tone  Tone
	Href  string
	// Key names the event for item actions ("Undo"); its title by default,
	// so give events an ID with WithKey.
	Key string
}

// WithKey returns the event with the key its item actions receive.
func (e Event) WithKey(key string) Event {
	e.Key = key
	return e
}

func (e Event) key() string {
	if e.Key != "" {
		return e.Key
	}
	return e.Title
}

// NewEvent returns an event.
func NewEvent(title string, at time.Time) Event {
	return Event{Title: title, At: at}
}

// By returns the event with who did it.
func (e Event) By(actor string) Event {
	e.Actor = actor
	return e
}

// WithDescription returns the event with a line under its title.
func (e Event) WithDescription(description string) Event {
	e.Description = description
	return e
}

// WithIcon returns the event with an icon in its marker, tinted with tone.
func (e Event) WithIcon(i *icon.Icon, tone ...Tone) Event {
	e.Icon = i
	if len(tone) > 0 {
		e.Tone = tone[0]
	}
	return e
}

// WithTone returns the event with a tinted marker.
func (e Event) WithTone(tone Tone) Event {
	e.Tone = tone
	return e
}

// WithLink returns the event linking to href.
func (e Event) WithLink(href string) Event {
	e.Href = href
	return e
}

// Timeline is a feed of recent events, newest first: an audit trail, an
// order's history, a deploy log.
type Timeline struct {
	Base[*Timeline, *TimelineConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	EventsArr      tools.Resolvable[Ctx, []Event]
	LinksArr       tools.Resolvable[Ctx, []Link]
	LimitInt       int
}

// TimelineConcrete is a resolved Timeline, the payload of ViewTimeline.
type TimelineConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Events      []Event
	Links       []Link
	Now         time.Time
}

func (c *TimelineConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewTimeline, c)
}

var timelineKind = newKind(ResolverTimeline, ViewTimeline, resolveTimeline, timelineView)

// NewTimeline builds a timeline at slug.
func NewTimeline(slug string) *Timeline {
	c := &Timeline{}
	c.Base = newBase(c, timelineKind, slug)
	return c
}

// Title sets the card's title.
func (c *Timeline) Title(title string) *Timeline {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Timeline) Description(description string) *Timeline {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Timeline) Icon(i *icon.Icon) *Timeline {
	c.IconObj = i
	return c
}

// Events sets the entries, newest first.
func (c *Timeline) Events(events ...Event) *Timeline {
	tools.SetFieldValue(&c.EventsArr, events)
	return c
}

// EventsFn is a callback wrapper for Events.
func (c *Timeline) EventsFn(fn func(ctx Ctx) []Event) *Timeline {
	tools.SetFieldValue(&c.EventsArr, fn)
	return c
}

// Limit shows only the first n entries.
func (c *Timeline) Limit(n int) *Timeline {
	c.LimitInt = n
	return c
}

// Links sets the buttons in the card's footer ("View all activity").
func (c *Timeline) Links(links ...Link) *Timeline {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// ItemActions puts buttons on every event ("Undo", "Acknowledge");
// ctx.Item() is the event's key.
func (c *Timeline) ItemActions(actions ...*Action) *Timeline {
	return c.setItemActions(func(ctx Ctx) []string { return eventKeys(c.events(ctx)) }, actions)
}

func (c *Timeline) events(ctx Ctx) []Event {
	events := c.EventsArr.Get(ctx)
	if c.LimitInt > 0 && len(events) > c.LimitInt {
		events = events[:c.LimitInt]
	}
	return events
}

func eventKeys(events []Event) []string {
	keys := make([]string, len(events))
	for i, e := range events {
		keys[i] = e.key()
	}
	return keys
}

func resolveTimeline(ctx Ctx, v *Timeline) (*TimelineConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	events := v.events(ctx)
	v.resolveItemActions(ctx, &frame, eventKeys(events))
	return &TimelineConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Events:      events,
		Links:       v.LinksArr.Get(ctx),
		Now:         now(),
	}, nil
}

// Checklist //

// Task is one step of a checklist.
type Task struct {
	Title       string
	Description string
	Done        bool
	// ActionLabel and ActionHref add a link to an unfinished task.
	ActionLabel string
	ActionHref  string
	// Key names the task for item actions; its title by default.
	Key string
}

// WithKey returns the task with the key its item actions receive.
func (tk Task) WithKey(key string) Task {
	tk.Key = key
	return tk
}

func (tk Task) key() string {
	if tk.Key != "" {
		return tk.Key
	}
	return tk.Title
}

func taskKeys(tasks []Task) []string {
	keys := make([]string, len(tasks))
	for i, tk := range tasks {
		keys[i] = tk.key()
	}
	return keys
}

// NewTask returns a task.
func NewTask(title string, done bool) Task {
	return Task{Title: title, Done: done}
}

// WithDescription returns the task with a line under its title.
func (tk Task) WithDescription(description string) Task {
	tk.Description = description
	return tk
}

// WithAction returns the task with a button while it is unfinished.
func (tk Task) WithAction(label, href string) Task {
	tk.ActionLabel, tk.ActionHref = label, href
	return tk
}

// Checklist is a list of tasks with a progress bar: onboarding, a setup
// guide, a launch checklist.
type Checklist struct {
	Base[*Checklist, *ChecklistConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	TasksArr       tools.Resolvable[Ctx, []Task]
}

// ChecklistConcrete is a resolved Checklist, the payload of ViewChecklist.
type ChecklistConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Tasks       []Task
}

func (c *ChecklistConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewChecklist, c)
}

func (c *ChecklistConcrete) done() int {
	n := 0
	for _, tk := range c.Tasks {
		if tk.Done {
			n++
		}
	}
	return n
}

// next is the index of the first unfinished task, or -1.
func (c *ChecklistConcrete) next() int {
	for i, tk := range c.Tasks {
		if !tk.Done {
			return i
		}
	}
	return -1
}

func (c *ChecklistConcrete) progress(ctx context.Context) Badge {
	if len(c.Tasks) > 0 && c.done() == len(c.Tasks) {
		return NewBadge(t(ctx, "checklist.done"), ToneSuccess)
	}
	return NewBadge(t(ctx, "checklist.progress", c.done(), len(c.Tasks)), TonePrimary)
}

var checklistKind = newKind(ResolverChecklist, ViewChecklist, resolveChecklist, checklistView)

// NewChecklist builds a checklist at slug.
func NewChecklist(slug string) *Checklist {
	c := &Checklist{}
	c.Base = newBase(c, checklistKind, slug)
	return c
}

// Title sets the card's title.
func (c *Checklist) Title(title string) *Checklist {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Checklist) Description(description string) *Checklist {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Checklist) Icon(i *icon.Icon) *Checklist {
	c.IconObj = i
	return c
}

// Tasks sets the tasks, in order.
func (c *Checklist) Tasks(tasks ...Task) *Checklist {
	tools.SetFieldValue(&c.TasksArr, tasks)
	return c
}

// TasksFn is a callback wrapper for Tasks, so each task can be checked off
// from the app's own state.
func (c *Checklist) TasksFn(fn func(ctx Ctx) []Task) *Checklist {
	tools.SetFieldValue(&c.TasksArr, fn)
	return c
}

// ItemActions puts buttons on every task ("Mark done", "Skip"); ctx.Item() is
// the task's key (WithKey, or its title). Read the task's state in HiddenFn
// to show an action on unfinished tasks only.
func (c *Checklist) ItemActions(actions ...*Action) *Checklist {
	return c.setItemActions(func(ctx Ctx) []string { return taskKeys(c.TasksArr.Get(ctx)) }, actions)
}

func resolveChecklist(ctx Ctx, v *Checklist) (*ChecklistConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	tasks := v.TasksArr.Get(ctx)
	v.resolveItemActions(ctx, &frame, taskKeys(tasks))
	return &ChecklistConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Tasks:       tasks,
	}, nil
}

// Stepper //

// StepState is where a step of a stepper stands.
type StepState string

const (
	StepComplete StepState = "complete"
	StepCurrent  StepState = "current"
	StepUpcoming StepState = "upcoming"
	StepFailed   StepState = "failed"
)

// Step is one stage of a stepper.
type Step struct {
	Label       string
	Description string
	State       StepState
	// Meta is a muted line under the label (a time, an owner).
	Meta string
	// Key names the step for item actions ("Retry"); its label by default.
	Key string
}

// WithKey returns the step with the key its item actions receive.
func (s Step) WithKey(key string) Step {
	s.Key = key
	return s
}

func (s Step) key() string {
	if s.Key != "" {
		return s.Key
	}
	return s.Label
}

func stepKeys(steps []Step) []string {
	keys := make([]string, len(steps))
	for i, s := range steps {
		keys[i] = s.key()
	}
	return keys
}

// NewStep returns a step.
func NewStep(label string, state StepState) Step {
	return Step{Label: label, State: state}
}

// WithDescription returns the step with a line under its label.
func (s Step) WithDescription(description string) Step {
	s.Description = description
	return s
}

// WithMeta returns the step with a muted line (a time, an owner).
func (s Step) WithMeta(meta string) Step {
	s.Meta = meta
	return s
}

// StepsAt makes a step for each label: those before current complete, the
// one at current in progress and the rest upcoming.
func StepsAt(current int, labels ...string) []Step {
	steps := make([]Step, len(labels))
	for i, label := range labels {
		state := StepUpcoming
		switch {
		case i < current:
			state = StepComplete
		case i == current:
			state = StepCurrent
		}
		steps[i] = NewStep(label, state)
	}
	return steps
}

// Stepper shows a process as stages: an order from placed to delivered, a
// release from build to production, an application under review.
type Stepper struct {
	Base[*Stepper, *StepperConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	StepsArr       tools.Resolvable[Ctx, []Step]
	VerticalBool   bool
}

// StepperConcrete is a resolved Stepper, the payload of ViewStepper.
type StepperConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Steps       []Step
	Vertical    bool
}

func (c *StepperConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewStepper, c)
}

var stepperKind = newKind(ResolverStepper, ViewStepper, resolveStepper, stepperView)

// NewStepper builds a stepper at slug.
func NewStepper(slug string) *Stepper {
	c := &Stepper{}
	c.Base = newBase(c, stepperKind, slug)
	return c
}

// Title sets the card's title.
func (c *Stepper) Title(title string) *Stepper {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// TitleFn is a callback wrapper for Title.
func (c *Stepper) TitleFn(fn func(ctx Ctx) string) *Stepper {
	tools.SetFieldValue(&c.TitleStr, fn)
	return c
}

// Description sets the line under the title.
func (c *Stepper) Description(description string) *Stepper {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Stepper) Icon(i *icon.Icon) *Stepper {
	c.IconObj = i
	return c
}

// Steps sets the stages, in order.
func (c *Stepper) Steps(steps ...Step) *Stepper {
	tools.SetFieldValue(&c.StepsArr, steps)
	return c
}

// StepsFn is a callback wrapper for Steps.
func (c *Stepper) StepsFn(fn func(ctx Ctx) []Step) *Stepper {
	tools.SetFieldValue(&c.StepsArr, fn)
	return c
}

// ItemActions puts buttons on every step ("Retry" on a failed one, "Approve"
// on the current one); ctx.Item() is the step's key. Use HiddenFn to show an
// action on some steps only.
func (c *Stepper) ItemActions(actions ...*Action) *Stepper {
	return c.setItemActions(func(ctx Ctx) []string { return stepKeys(c.StepsArr.Get(ctx)) }, actions)
}

// Vertical stacks the stages top to bottom, with room for descriptions.
// Horizontal steppers stack on narrow screens too.
func (c *Stepper) Vertical() *Stepper {
	c.VerticalBool = true
	return c
}

func resolveStepper(ctx Ctx, v *Stepper) (*StepperConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	steps := v.StepsArr.Get(ctx)
	v.resolveItemActions(ctx, &frame, stepKeys(steps))
	return &StepperConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Steps:       steps,
		Vertical:    v.VerticalBool,
	}, nil
}

func (s Step) stateLabel(ctx context.Context) string {
	state := s.State
	if state == "" {
		state = StepUpcoming
	}
	return t(ctx, "stepper."+string(state))
}
