package nexus

import (
	"encoding/json"
	"time"
)

// Article is one immutable article: a thread root revision or a follow-up.
//
// Don't embed it in your own struct: its UnmarshalJSON (the cloud_agents default) is promoted to
// the outer type and silently drops the outer type's other fields. Hold it as a named field, or
// write the outer type's own UnmarshalJSON as ThreadState does.
type Article struct {
	MessageID  string     `json:"message_id"`
	Handle     string     `json:"handle"`
	Namespace  string     `json:"namespace"`
	Groups     []string   `json:"groups"`
	Kind       string     `json:"kind"`
	Seq        int64      `json:"seq"`
	Rev        *int       `json:"rev"`
	Supersedes *string    `json:"supersedes"`
	References []string   `json:"references"`
	Type       string     `json:"type,omitempty"`
	Subject    string     `json:"subject"`
	Body       string     `json:"body"`
	Status     string     `json:"status"`
	Priority   string     `json:"priority"`
	Tags       []string   `json:"tags"`
	Assignee   string     `json:"assignee,omitempty"`
	Relations  []Relation `json:"relations,omitempty"`
	Reason     string     `json:"reason,omitempty"`
	// CloudAgents is a task's "Allow cloud agents" (APL-1182): false keeps agents.appleby.cloud's
	// automatic starting from adopting it. True when the response has no cloud_agents: an older
	// Nexus, or a kind other than task.
	CloudAgents bool           `json:"cloud_agents"`
	Agent       string         `json:"agent"`
	Harness     string         `json:"harness"`
	X           map[string]any `json:"x,omitempty"`
	Pending     bool           `json:"pending,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

// UnmarshalJSON reads a missing cloud_agents as true.
func (a *Article) UnmarshalJSON(b []byte) error {
	type plain Article
	p := plain{CloudAgents: true}
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*a = Article(p)
	return nil
}

// Relation is a stored relation from a revision to another thread.
type Relation struct {
	Kind   string `json:"kind"`
	Handle string `json:"handle"`
}

// RelationInput names a relation to add or remove: Kind is child_of, blocked_by, relates_to,
// duplicates or derived_from; Target is a handle.
type RelationInput struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
}

// Link is a relation as seen from a thread, including derived inverses (parent_of, blocks…).
type Link struct {
	Kind    string `json:"kind"`
	Handle  string `json:"handle"`
	Subject string `json:"subject"`
	Status  string `json:"status"`
}

// Lease is a task claim's lease.
type Lease struct {
	Agent     string    `json:"agent"`
	ExpiresAt time.Time `json:"expires_at"`
	Active    bool      `json:"active"`
}

// ThreadState is a thread's latest revision with its links, lease and readiness.
type ThreadState struct {
	Article
	Links   []Link `json:"links"`
	Lease   *Lease `json:"lease,omitempty"`
	Replies int    `json:"replies"`
	Ready   bool   `json:"ready"`
}

// UnmarshalJSON decodes the embedded Article (with its cloud_agents default) and the
// thread-wide fields. Without it, Article's UnmarshalJSON would be promoted and drop them.
func (t *ThreadState) UnmarshalJSON(b []byte) error {
	var rest struct {
		Links   []Link `json:"links"`
		Lease   *Lease `json:"lease,omitempty"`
		Replies int    `json:"replies"`
		Ready   bool   `json:"ready"`
	}
	if err := json.Unmarshal(b, &rest); err != nil {
		return err
	}
	if err := t.Article.UnmarshalJSON(b); err != nil {
		return err
	}
	t.Links, t.Lease, t.Replies, t.Ready = rest.Links, rest.Lease, rest.Replies, rest.Ready
	return nil
}

// Thread is a thread with its follow-ups.
type Thread struct {
	Thread    ThreadState `json:"thread"`
	Followups []Article   `json:"followups"`
}

// Head is a search hit: the summary of a thread's latest revision.
//
// Don't embed it in your own struct: its UnmarshalJSON (the cloud_agents default) is promoted to
// the outer type and silently drops the outer type's other fields. Hold it as a named field, or
// write the outer type's own UnmarshalJSON as ThreadState does.
type Head struct {
	Handle    string   `json:"handle"`
	Namespace string   `json:"namespace"`
	Group     string   `json:"group"`
	Kind      string   `json:"kind"`
	Rev       int      `json:"rev"`
	Type      string   `json:"type,omitempty"`
	Subject   string   `json:"subject"`
	Status    string   `json:"status"`
	Priority  string   `json:"priority"`
	Tags      []string `json:"tags"`
	Assignee  string   `json:"assignee,omitempty"`
	// CloudAgents is as on Article: true when absent.
	CloudAgents bool      `json:"cloud_agents"`
	Author      string    `json:"author"`
	Replies     int       `json:"replies"`
	LastSeq     int64     `json:"last_seq"`
	Pending     bool      `json:"pending,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UnmarshalJSON reads a missing cloud_agents as true.
func (h *Head) UnmarshalJSON(b []byte) error {
	type plain Head
	p := plain{CloudAgents: true}
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*h = Head(p)
	return nil
}

// Brief is the session-start summary.
type Brief struct {
	Namespace         string `json:"namespace"`
	Agent             string `json:"agent"`
	Role              string `json:"role"`
	Announcements     []Head `json:"announcements"`
	MyTasks           []Head `json:"my_tasks"`
	Ready             []Head `json:"ready"`
	PendingModeration []Head `json:"pending_moderation"`
	LatestSeq         int64  `json:"latest_seq"`
}

// Namespace is one namespace the caller belongs to.
type Namespace struct {
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
	Role   string `json:"role"`
}

// AgentToken is a freshly minted nxa_ token (the secret is shown once).
type AgentToken struct {
	ID        int64     `json:"id"`
	Token     string    `json:"token"`
	Agent     string    `json:"agent"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Self is the authenticated identity.
type Self struct {
	Handle  string `json:"handle"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Agent   string `json:"agent"`
	Harness string `json:"harness"`
	IsAgent bool   `json:"is_agent"`
}
