# Phase 0 — ForumML / FML Foundation Milestone

This should be treated as the **architecture and research phase**, not as a period for building the product UI.

The objective is to leave Phase 0 with enough specification that an engineer can begin implementation **without making fundamental architectural decisions while coding**.

I would call the language **FML — ForumML**, with `.fml` as the file extension.

The Phase 0 output should be:

```text
docs/
├── 00-project/
│   ├── principles.md
│   ├── glossary.md
│   └── architecture.md
│
├── 01-fml/
│   ├── specification.md
│   ├── grammar.md
│   ├── document-model.md
│   ├── validation.md
│   └── extensions.md
│
├── 02-document/
│   └── document-model.md
│
├── 03-revision/
│   └── revision-model.md
│
├── 04-annotation/
│   └── annotation-model.md
│
├── 05-breakpoint/
│   └── breakpoint-model.md
│
├── 06-sync/
│   └── synchronization-model.md
│
├── 07-storage/
│   ├── storage-model.md
│   ├── sqlite.md
│   ├── backup.md
│   └── replication.md
│
├── 08-security/
│   └── security-model.md
│
├── 09-research/
│   ├── research-log.md
│   ├── bibliography.md
│   └── decisions.md
│
└── 10-implementation/
    ├── implementation-plan.md
    ├── test-strategy.md
    └── phase-0-exit.md
```

The important distinction is:

> **Research produces evidence. Specifications turn that evidence into rules. Implementation documents turn the rules into engineering work.**

---

# Phase 0 master objective

At the end of Phase 0, the team must be able to answer all of these precisely:

1. What is an FML document?
    
2. What is an FML element?
    
3. What does `<entry>` mean?
    
4. How is FML parsed?
    
5. What is the canonical document representation?
    
6. How is a document stored?
    
7. What exactly is a revision?
    
8. How does an annotation survive edits?
    
9. What exactly is a breakpoint?
    
10. How does a breakpoint become orphaned?
    
11. How do comments attach to breakpoints?
    
12. How does offline state work?
    
13. What happens when offline changes conflict?
    
14. What does SQLite own?
    
15. What does SQLite WASM own?
    
16. What does LiteFS own?
    
17. What does replication guarantee?
    
18. What does backup guarantee?
    
19. What happens if JavaScript fails?
    
20. What happens if OPFS is unavailable?
    
21. What happens if replication fails?
    
22. What input is trusted?
    
23. What input is untrusted?
    
24. What is the security boundary?
    
25. What is stable in FML 0.1?
    
26. What can change before FML 1.0?
    
27. What is required before an implementation can claim FML 0.1 compliance?
    

If any of those are still answered with "we'll decide during implementation," **Phase 0 is not finished**.

---

# Milestone 0.1 — Project principles

**Time:** 0.5–1 day

Create:

```text
docs/00-project/principles.md
```

## Define these as hard architectural principles

### P1 — Document first

The primary object is an `entry`/document, not a post.

### P2 — Location first

Discussion attaches to a location in a document.

### P3 — History is immutable

Published revisions are never modified.

### P4 — Semantics before presentation

FML describes meaning, not CSS.

### P5 — FML is independent of HTML

FML may serialize to HTML, but FML is not defined by browser behavior.

### P6 — SQLite is the reference persistence implementation

A standalone deployment must work with one SQLite database.

### P7 — Optional infrastructure cannot become mandatory architecture

LiteFS, local SQLite WASM, external backups, etc. enhance the system but do not redefine it.

### P8 — Progressive enhancement

The document must remain readable without the full client runtime.

### P9 — Server is canonical

Local browser state is a replica/cache/workspace, not the authoritative document database.

### P10 — Extensions cannot compromise the security boundary

FML extensions are declarative unless a future extension system explicitly introduces sandboxed execution.

### P11 — Stable identity matters more than offsets

Text positions are selectors, not permanent identity.

### P12 — Every subsystem must have a failure mode

The system must specify what happens when:

```text
JavaScript fails
SQLite WASM fails
OPFS fails
network fails
SSE fails
replica fails
primary fails
backup fails
anchor resolution fails
```

### Acceptance

This milestone is complete when every later specification can reference these principles and no later architecture decision contradicts them.

---

# Milestone 0.2 — Research program

**Time:** approximately 15–20 research days for one engineer; 8–12 days if two engineers work in parallel.

The research should not be:

> "Read about everything."

It should be:

> **Question → source → experiment → conclusion → architectural decision.**

Use a research record like:

```text
Question:
Can a ForumML annotation reliably survive text edits?

Sources:
W3C Web Annotation
ProseMirror model
Git object/history model

Experiment:
Move/delete/duplicate annotated text.

Result:
...

Decision:
...

Confidence:
High / Medium / Low

Open questions:
...
```

---

# Research resource matrix

|Area|Essential resources|Questions to answer|Research time|
|---|---|---|--:|
|FML / markup|WHATWG HTML parsing; XML concepts; ProseMirror document schema|How should FML parse? What grammar? What is an element? How is malformed input handled?|3 days|
|Document model|ProseMirror model/schema; DOM concepts|What is a document node? How are blocks/inline nodes represented?|2 days|
|Revision|Git object/commit model; diff/patch research|Snapshot vs operations? DAG? hashes? merge?|2 days|
|Annotation|W3C Web Annotation|How do selectors survive edits?|3 days|
|Breakpoint|VS Code concepts + annotation research|What makes a breakpoint different from a marker/comment?|1 day|
|Synchronization|HTTP semantics; SSE; CRDT research|What is local state? What is an operation? How are conflicts handled?|3 days|
|Storage|SQLite/WAL/backup/FTS5|How should the database be structured?|2 days|
|SQLite WASM|SQLite WASM + OPFS|How does local persistence work? What are browser limitations?|2 days|
|Replication|LiteFS|What consistency and failure guarantees actually exist?|2 days|
|Security|OWASP ASVS + XSS/CSRF/input validation|What is the complete threat model?|3 days|

Some of these can happen concurrently.

---

# 1. FML Specification

**Research:** 3 days  
**Specification:** 2 days  
**Implementation design:** 1 day

Primary references:

- [WHATWG HTML Living Standard — Custom Elements](https://html.spec.whatwg.org/multipage/custom-elements.html?utm_source=chatgpt.com)
    
- [WHATWG HTML Living Standard — Parsing](https://html.spec.whatwg.org/multipage/parsing.html?utm_source=chatgpt.com)
    
- [ProseMirror document model](https://github.com/ProseMirror/prosemirror-model?utm_source=chatgpt.com)
    
- [ProseMirror Guide — Schemas and transactions](https://prosemirror.net/docs/guide/?utm_source=chatgpt.com)
    

The WHATWG specification is especially important because HTML's parser has its own defined parsing model; FML should not accidentally inherit undocumented browser parsing behavior. ([HTML Living Standard](https://html.spec.whatwg.org/multipage/parsing.html?utm_source=chatgpt.com "HTML Standard"))

## Questions

### Syntax

- What characters are legal?
    
- Are element names case-sensitive?
    
- Are attributes case-sensitive?
    
- How are quotes handled?
    
- Are comments supported?
    
- Are entities supported?
    
- Is whitespace significant?
    
- How are malformed documents handled?
    
- Is FML XML-like, HTML-like, or independently parsed?
    

### Elements

Define the core vocabulary.

I recommend initially:

```text
<entry>
<title>
<metadata>
<author>
<content>

<section>
<heading>
<paragraph>
<quote>
<list>
<item>

<marker>
<breakpoint>
<source>
<reference>

<switch>
<case>
<default>
```

Do **not** create 50 elements in v0.1.

### Attributes

Define:

```text
id
type
role
language
version
```

and precisely define where each is legal.

### Extensibility

Answer:

> How does a third party add an FML element without changing FML Core?

### Namespaces

Do not assume arbitrary tags are automatically safe.

Define an extension namespace mechanism before allowing extensions.

### Rendering

Define:

```text
FML → AST → HTML
```

not:

```text
FML → browser → hope
```

---

# FML 0.1 draft specification

This should become the starting point for `docs/01-fml/specification.md`.

## 1. Identity

```text
Language name: ForumML
Abbreviation: FML
File extension: .fml
Initial version: 0.1
```

## 2. Purpose

FML is a semantic document language for documents that support:

```text
publication
versioning
annotation
breakpoints
discussion
provenance
```

## 3. Processing model

The normative pipeline is:

```text
FML source
    ↓
Tokenizer
    ↓
Parser
    ↓
FML AST
    ↓
Validator
    ↓
Document Model
    ↓
Renderer / persistence / analysis
```

## 4. Core principle

An FML element describes **semantic structure**, not presentation.

Therefore:

```text
<marker type="fact">
```

is valid semantics.

This is not:

```text
<marker color="green">
```

because color is presentation.

## 5. Entry

```html
<entry id="entry-001">
    <title>Example</title>

    <content>
        <paragraph>
            Example content.
        </paragraph>
    </content>
</entry>
```

An `entry` is the root unit of publishable FML content.

## 6. Content

`content` contains document structure.

The content model must distinguish:

```text
block nodes
inline nodes
annotations
structural metadata
```

## 7. Marker

```html
<marker type="misinformation">
    The disputed claim.
</marker>
```

A marker identifies a semantic annotation over a text range.

It does not itself represent a discussion thread.

## 8. Breakpoint

```html
<breakpoint type="question">
    Why is this claim supported?
</breakpoint>
```

A breakpoint identifies a persistent discussion point attached to document content.

The visible text inside a breakpoint in the source format is not necessarily the canonical comment. The persisted discussion model owns comments.

## 9. Source

```html
<source id="source-1">
    ...
</source>
```

A source represents provenance/evidence associated with content.

## 10. Switch

`switch` represents declarative alternative content.

It must not become an arbitrary programming construct.

## 11. Extensions

Core FML has a closed vocabulary.

Extensions are registered separately.

An extension must specify:

```text
name
version
elements
attributes
content model
validation rules
serialization
security classification
```

## 12. Unknown elements

FML 0.1 must specify whether an unknown extension:

```text
fails validation
```

or:

```text
is preserved but not rendered
```

I recommend:

> **Unknown elements are preserved by tolerant tooling but rejected by strict validation.**

That gives editors forward compatibility without allowing invalid documents to silently become canonical.

---

# FML acceptance criteria

FML 0.1 is not complete until you have:

```text
✓ formal grammar
✓ core vocabulary
✓ attribute rules
✓ nesting/content rules
✓ ID rules
✓ whitespace rules
✓ escaping rules
✓ extension rules
✓ error rules
✓ version rules
✓ serialization rules
✓ HTML rendering rules
✓ AST definition
✓ conformance tests
```

And at least:

```text
100+ valid fixtures
100+ invalid fixtures
```

before calling the parser mature enough for the application.

---

# 2. Document Model

**Research:** 2 days  
**Specification:** 2 days  
**Implementation design:** 1 day

Use ProseMirror's schema/document model as a conceptual reference, not as a dependency. Its model explicitly separates node structure, schema, positions, fragments, marks and DOM serialization. ([GitHub](https://github.com/ProseMirror/prosemirror-model/blob/master/src/README.md?utm_source=chatgpt.com "prosemirror-model/src/README.md at master · ProseMirror/prosemirror-model · GitHub"))

## Questions

You must answer:

- What is a document?
    
- What is a block?
    
- What is inline content?
    
- What has an ID?
    
- Which IDs remain stable across revisions?
    
- What is mutable?
    
- What is immutable?
    
- Can blocks move?
    
- Can blocks split?
    
- Can blocks merge?
    
- Can annotations overlap?
    
- Can annotations nest?
    
- Can breakpoints overlap?
    
- What constitutes document equality?
    
- What constitutes semantic equality?
    
- What constitutes textual equality?
    

---

# Proposed document model

```text
Document
│
├── id
├── metadata
├── current_revision
│
└── Revision
    │
    └── Root
        │
        ├── Block
        │   ├── id
        │   ├── type
        │   └── children
        │
        └── Inline
            ├── text
            ├── marker
            └── reference
```

A document node should have a stable identity:

```text
block:p_01J...
```

The **content inside it can change** without necessarily changing the block identity.

---

# Document identity rules

A node ID must:

- be unique within its document;
    
- remain stable when the node is edited;
    
- not encode its position;
    
- not encode its revision;
    
- not be reused after deletion.
    

Do not use:

```text
paragraph-1
paragraph-2
paragraph-3
```

as positional identity.

Prefer opaque IDs.

---

# Document acceptance criteria

Before implementation proceeds:

```text
✓ AST defined
✓ node types defined
✓ valid parent/child relationships defined
✓ identity rules defined
✓ mutation rules defined
✓ serialization defined
✓ equality rules defined
✓ annotation interaction defined
✓ revision interaction defined
```

Then write model-level tests before the editor exists.

---

# 3. Revision Model

**Research:** 2 days  
**Specification:** 2 days  
**Implementation design:** 1 day

Primary conceptual reference:

[Git Internals — Objects](https://git-scm.com/book/en/v2/Git-Internals-Git-Objects?utm_source=chatgpt.com)

Git's model is useful because commits retain parent relationships and identify snapshots, producing a history graph rather than merely overwriting the current file. ([Git SCM](https://git-scm.com/book/en/Git-Internals-Git-Objects?utm_source=chatgpt.com "Git - Git Objects"))

## Questions

- Is every saved edit a revision?
    
- Are drafts revisions?
    
- Are revisions immutable?
    
- Can revisions have multiple parents?
    
- Are revisions content-addressed?
    
- What hash algorithm?
    
- What is the canonical serialization being hashed?
    
- Can a revision be reconstructed exactly?
    
- How are concurrent edits represented?
    
- How are merges represented?
    
- Can users branch documents?
    
- Can a revision be reverted?
    
- Is reverting a new revision?
    
- How long is history retained?
    
- Can history be garbage-collected?
    

---

# Proposed revision model

```text
Revision
├── id
├── document_id
├── parent_revision_id
├── author_id
├── created_at
├── message
├── root_hash
└── state
```

Later:

```text
Revision
├── parent_1
└── parent_2
```

for merges.

A revision is:

> **An immutable, addressable state of an entry.**

---

# Important rule

Do not make the diff the source of truth.

Store the canonical revision state.

Generate diffs between revisions.

```text
Revision 12
      ↓
Revision 13
      ↓
diff(12,13)
```

not:

```text
Revision 12
+
patch
+
patch
+
patch
=
current state
```

You may later store operations for efficiency/audit, but the canonical revision must remain reconstructible.

---

# Revision acceptance criteria

Given:

```text
R1
R2
R3
```

the system must reconstruct each state independently.

You must test:

```text
✓ create
✓ read
✓ diff
✓ restore
✓ concurrent edit
✓ parent validation
✓ hash verification
✓ corruption detection
✓ history traversal
```

A test must prove:

> Restoring R1 does not modify R1; it creates a new revision whose content equals R1.

---

# 4. Annotation Model

**Research:** 3 days  
**Specification:** 2 days  
**Implementation design:** 2 days

This is one of the most important research areas.

Primary reference:

[W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/?utm_source=chatgpt.com)

The W3C model explicitly defines targets and selectors including TextQuoteSelector, TextPositionSelector and RangeSelector. ([W3C](https://www.w3.org/TR/annotation-model/?utm_source=chatgpt.com "Web Annotation Data Model"))

## Questions

- What is an annotation?
    
- Is it attached to a revision or document?
    
- How does it survive edits?
    
- What happens if the text disappears?
    
- What if the text occurs twice?
    
- What if the text moves?
    
- What if the text changes slightly?
    
- Can annotations overlap?
    
- Can annotations nest?
    
- Can annotations cover multiple blocks?
    
- What is the canonical selector?
    
- How is a selector normalized?
    
- How are Unicode characters counted?
    
- What happens with composed characters?
    
- What happens with whitespace normalization?
    

---

# Proposed annotation model

```text
Annotation
├── id
├── document_id
├── created_by
├── created_at
├── type
├── target
│   ├── revision_id
│   ├── node_id
│   ├── text_quote
│   ├── text_position
│   └── range
└── state
```

Use multiple selectors.

### Text position

```text
start
end
```

### Text quote

```text
exact
prefix
suffix
```

The W3C model defines text-position ranges with a zero-based start and exclusive end, and its text-quote model provides contextual matching.

---

# Anchor resolution states

```text
EXACT
SHIFTED
AMBIGUOUS
ORPHANED
```

Never silently resolve an ambiguous annotation.

---

# Anchor algorithm research

You need actual experiments here.

Create a corpus:

```text
100 original passages
1000 synthetic edits
```

Test:

```text
insert before
insert after
delete before
delete target
replace target
move target
duplicate target
split paragraph
merge paragraphs
reorder paragraphs
normalize whitespace
change punctuation
change Unicode
```

Measure:

```text
correct resolution %
false resolution %
ambiguous resolution %
orphan detection %
```

### Acceptance

Do not approve the anchor engine merely because it works on five examples.

Set a target:

```text
0 silent misattachments
```

A false positive is worse than an orphan.

---

# 5. Breakpoint Model

**Research:** 1 day  
**Specification:** 1 day  
**Implementation design:** 1 day

The breakpoint is your unique product primitive.

Define it formally:

> A breakpoint is a persistent discussion target associated with a document location and capable of holding a discussion thread.

---

# Questions

- Is a breakpoint an annotation?
    
- Can a breakpoint exist without comments?
    
- Can a breakpoint point to a range?
    
- Can it point to a block?
    
- Can it point to an entire document?
    
- What happens when its target disappears?
    
- Can it be resolved?
    
- Can it be locked?
    
- Can it be moved?
    
- Can multiple breakpoints target the same text?
    
- Can a breakpoint be converted into another type?
    

---

# Proposed relationship

```text
Annotation
    │
    ├── Marker
    │
    └── Breakpoint
            │
            └── Comment Thread
```

But don't necessarily make `Breakpoint` a database subtype of `Annotation`.

Semantically they share targeting.

Operationally they have different behavior.

---

# Breakpoint states

```text
OPEN
RESOLVED
LOCKED
ORPHANED
ARCHIVED
```

Breakpoint types:

```text
QUESTION
SOURCE
CHALLENGE
CONTEXT
FACT_CHECK
CLARIFICATION
```

Do not create "misinformation breakpoint."

That belongs to the annotation/marker system.

---

# Breakpoint acceptance

A test must prove:

```text
select text
→ create breakpoint
→ reload
→ locate breakpoint
→ edit document
→ resolve breakpoint
→ display correct target
→ open discussion
```

And:

```text
delete target
→ breakpoint becomes ORPHANED
```

not:

```text
delete target
→ breakpoint disappears
```

---

# 6. Synchronization Model

**Research:** 3 days  
**Specification:** 2 days  
**Implementation design:** 2 days

This area needs a strict separation between:

```text
online
offline
local
synchronization
replication
```

These are not the same thing.

---

# Questions

### Client state

- What does the browser store?
    
- What is cached?
    
- What is authoritative?
    
- What is a draft?
    
- What is a pending operation?
    

### Operations

- What is an operation?
    
- Does every mutation have an ID?
    
- Are operations idempotent?
    
- How are retries handled?
    
- How are duplicate requests handled?
    

### Conflicts

- What happens when two users edit the same revision?
    
- What happens when an offline user edits stale content?
    
- What happens when a breakpoint is created against deleted text?
    
- What happens when a comment's parent disappears?
    

### Transport

- HTTP?
    
- SSE?
    
- WebSocket?
    
- Long polling fallback?
    

---

# Proposed synchronization model

```text
Server
  │
  │ canonical state
  │
  ▼
Client SQLite
  │
  ├── cached state
  ├── drafts
  └── pending operations
```

Every client mutation receives:

```text
operation_id
client_id
base_revision
operation_type
payload
created_at
```

Example:

```text
operation_id = op_123
base_revision = r_55
type = create_comment
target = breakpoint_12
```

---

# Idempotency

If the browser sends:

```text
op_123
```

twice, the server must not create two comments.

The server stores the operation identity/result.

```text
op_123 → accepted → comment_77
```

A retry returns:

```text
comment_77
```

---

# Sync states

```text
LOCAL
PENDING
SENT
ACKNOWLEDGED
REJECTED
CONFLICT
RETRY
```

---

# CRDT research

Research CRDTs, but **do not commit to CRDT implementation during Phase 0 unless the requirements prove simultaneous editing is mandatory**.

Your research question is:

> Do we need CRDT semantics, or is revision-based optimistic concurrency sufficient?

A useful research direction is the original CRDT literature and later practical systems.

If CRDTs remain out of scope, document:

```text
Decision:
FML v0.x uses revision-based optimistic concurrency.
CRDT collaboration is deferred.
Reason:
...
```

That is a legitimate engineering decision.

---

# Synchronization acceptance

You must simulate:

```text
network disappears
↓
10 local actions
↓
browser closes
↓
browser reopens
↓
network returns
↓
operations synchronize
```

Then:

```text
duplicate request
server restart
client restart
stale revision
conflict
deleted target
```

No acknowledged user action may disappear.

---

# 7. Storage Model

**Research:** 2 days  
**Specification:** 2 days  
**Implementation design:** 2 days

Primary references:

- [SQLite Documentation](https://sqlite.org/docs.html?utm_source=chatgpt.com)
    
- [SQLite WAL documentation](https://sqlite.org/wal.html?utm_source=chatgpt.com)
    
- [SQLite FTS5](https://sqlite.org/fts5.html?utm_source=chatgpt.com)
    
- [SQLite backup API](https://sqlite.org/backup.html?utm_source=chatgpt.com)
    
- [SQLite WASM documentation](https://www.sqlite.org/wasm/doc/trunk/index.md?utm_source=chatgpt.com)
    

---

# Storage layers

You need to define three separate storage systems.

## Server storage

```text
SQLite
```

Canonical.

## Browser storage

```text
SQLite WASM
+
OPFS
```

Local.

## Replication storage

```text
SQLite
+
LiteFS
```

Operational.

---

# Questions

- Which data is canonical?
    
- What is normalized?
    
- What is materialized?
    
- What can be rebuilt?
    
- What can be cached?
    
- What must be transactional?
    
- What requires foreign keys?
    
- What needs FTS5?
    
- What is backed up?
    
- What is replicated?
    
- What is excluded?
    
- How are migrations performed?
    
- How are old migrations retained?
    

---

# Proposed logical database

```text
users
sessions

entries
entry_revisions
document_nodes

annotations
annotation_targets

breakpoints
comments
comment_revisions

sources
references

operations
sync_cursors

fts_entries
fts_comments
fts_sources
```

Do not finalize column names until the document/revision specifications are accepted.

---

# Transaction boundaries

Define transactions around invariants.

For example:

```text
create breakpoint
+
create annotation target
+
create initial thread state
```

must either:

```text
all succeed
```

or:

```text
none succeed
```

Do not allow half-created domain objects.

---

# SQLite WASM research

The SQLite WASM documentation confirms that SQLite can use OPFS for browser-side persistence, and current documentation distinguishes VFS choices based on performance/concurrency requirements. OPFS is accessed through worker contexts in the relevant SQLite WASM configurations. ([SQLite](https://sqlite.org/wasm/doc/00fb1c4af8/persistence.md?utm_source=chatgpt.com "Persistent Storage Options"))

This must become an explicit engineering requirement:

```text
SQLite WASM runs in a worker.
```

Do not design the browser architecture around a main-thread SQLite database.

---

# OPFS acceptance

Test:

```text
✓ browser restart
✓ tab restart
✓ database persistence
✓ multiple tabs
✓ worker failure
✓ quota failure
✓ unsupported browser
✓ corrupted local DB
```

If OPFS is unavailable:

```text
online application still works.
```

---

# 8. Replication Model

**Research:** 2 days  
**Specification:** 1 day  
**Implementation design:** 1 day

Primary reference:

[LiteFS documentation](https://fly.io/docs/litefs/?utm_source=chatgpt.com)

LiteFS is designed to transparently replicate SQLite databases while keeping the application interface similar to ordinary local SQLite. It uses a primary/replica model because SQLite is single-writer, and its replication is asynchronous. ([Fly.io](https://fly.io/docs/litefs/how-it-works/?utm_source=chatgpt.com "How LiteFS Works · Fly Docs"))

---

# Questions

- What does "replicated" mean?
    
- How much lag is acceptable?
    
- Can replicas write?
    
- How is the primary selected?
    
- What happens when the primary disappears?
    
- What happens to unreplicated writes?
    
- How is split-brain handled?
    
- How do we detect stale replicas?
    
- How do backups differ from replicas?
    
- What happens if a replica is corrupted?
    

---

# Mandatory architectural rule

```text
Application
     ↓
SQLite API
     ↓
filesystem
     ↓
LiteFS
```

The application must not depend on LiteFS-specific database semantics.

---

# Replication model

```text
                 PRIMARY
                   │
             SQLite writes
                   │
                   ▼
                LiteFS
              /         \
             ▼           ▼
         replica A    replica B
```

The primary is the only writer.

LiteFS documents that only one node is primary and that replication is asynchronous. ([Fly.io](https://fly.io/docs/litefs/getting-started-fly/?utm_source=chatgpt.com "Getting Started with LiteFS on Fly.io · Fly Docs"))

---

# Important current caveat

As of the current documentation, LiteFS remains pre-1.0 and its documentation explicitly recommends independent off-site backups; its asynchronous replication also means acknowledged writes can exist on the primary before they have reached replicas. ([Fly.io](https://fly.io/docs/litefs/?utm_source=chatgpt.com "LiteFS - Distributed SQLite · Fly Docs"))

Therefore your storage specification must **not** say:

> LiteFS guarantees zero data loss.

It doesn't.

Your specification should state the exact durability target you can actually guarantee.

---

# Replication acceptance

You must test:

```text
primary failure
replica failure
network partition
stale replica
primary recovery
new primary
replica resynchronization
database checksum mismatch
backup restore
```

And document the expected result of every scenario.

---

# 9. Security Model

**Research:** 3 days  
**Specification:** 2 days  
**Implementation design:** 2 days

Primary reference:

[OWASP Application Security Verification Standard 5.0](https://owasp.org/www-project-application-security-verification-standard/?utm_source=chatgpt.com)

[OWASP ASVS / Cheat Sheet index](https://cheatsheetseries.owasp.org/IndexASVS.html?utm_source=chatgpt.com)

OWASP's current ASVS index maps application verification requirements to areas including encoding/sanitization, XSS prevention, injection prevention and SQL injection prevention. ([OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/IndexASVS.html?utm_source=chatgpt.com "Index ASVS - OWASP Cheat Sheet Series"))

---

# Threat model

You have at least these attacker classes:

```text
anonymous user
authenticated malicious user
malicious author
malicious extension author
compromised account
malicious moderator
malicious administrator
network attacker
malicious imported document
```

---

# Questions

### FML

- Can FML contain executable JavaScript?
    
- Can it contain arbitrary HTML?
    
- Can it contain SVG?
    
- Can it reference external resources?
    
- Can attributes contain URLs?
    
- Can extensions execute code?
    
- Can CSS be injected?
    

### Browser

- Can a marker produce XSS?
    
- Can a comment produce XSS?
    
- Can a source URL execute JavaScript?
    
- Can DOM APIs accidentally use unsafe HTML?
    

### Server

- Can FML cause parser exhaustion?
    
- Can a huge document exhaust memory?
    
- Can a recursive document cause stack overflow?
    
- Can an attacker cause expensive anchor resolution?
    
- Can a malicious query abuse FTS5?
    
- Can an attacker write outside the data directory?
    

### Authentication

- Session security?
    
- CSRF?
    
- password storage?
    
- session expiration?
    
- authorization?
    
- rate limiting?
    

---

# Security boundary

This should become one of the most important rules in the architecture:

```text
UNTRUSTED
    ↓
FML parser
    ↓
AST
    ↓
validator
    ↓
sanitizer
    ↓
safe document model
    ↓
renderer
```

Never:

```text
user input
 ↓
innerHTML
```

---

# Security acceptance

Before v0.1:

```text
✓ XSS tests
✓ HTML injection tests
✓ URL scheme tests
✓ CSS injection tests
✓ SQL injection tests
✓ CSRF tests
✓ authorization tests
✓ session tests
✓ parser fuzzing
✓ oversized document tests
✓ oversized annotation tests
✓ malformed FML tests
```

For v1.0, map the application against the relevant OWASP ASVS requirements.

---

# 10. Research on editing technology

This deserves its own short research milestone because the editor is unusually difficult.

**Time:** 2–3 days

Research:

[ProseMirror Guide](https://prosemirror.net/docs/guide/?utm_source=chatgpt.com)

[ProseMirror Model](https://github.com/ProseMirror/prosemirror-model?utm_source=chatgpt.com)

ProseMirror is particularly valuable as a **research reference** because it treats editing as transformations over a structured document and uses transactions rather than uncontrolled DOM mutation. ([Prosemirror](https://prosemirror.net/docs/guide/?utm_source=chatgpt.com "ProseMirror Guide"))

Questions:

- Should FML editing use `contenteditable`?
    
- How do selections map to document positions?
    
- How do DOM ranges map back to AST ranges?
    
- How are edits represented?
    
- How are undo/redo operations represented?
    
- How are annotations preserved during edits?
    
- How do structural operations work?
    
- How do block split/merge operations work?
    

### Acceptance

Build a tiny non-production prototype:

```text
paragraph
   ↓
select text
   ↓
replace text
   ↓
produce operation
   ↓
produce new document
```

If the team cannot explain that pipeline, **do not build the full editor**.

---

# 11. Research on diff

**Time:** 1–2 days

You need two different diff systems.

### Text diff

For:

```text
"old sentence"
vs
"new sentence"
```

### Structural diff

For:

```text
paragraph moved
paragraph split
marker added
breakpoint removed
```

Don't assume a character-level diff solves both.

The revision specification should define:

```text
text diff
structural diff
annotation diff
metadata diff
```

### Acceptance

Given two arbitrary revisions, the system can explain:

```text
added
removed
changed
moved
annotated
breakpoint-created
breakpoint-removed
```

---

# 12. Research on browser portability

**Time:** 1 day

Test:

```text
Chrome
Firefox
Safari
mobile Safari
Chromium Android
```

especially:

```text
Selection API
contenteditable
Web Workers
OPFS
Service Worker
SSE
Web Components
```

The HTML specification lists current Web Components support across modern browsers, but your FML runtime should not assume that every optional browser capability has identical behavior. ([HTML Living Standard](https://html.spec.whatwg.org/dev/custom-elements.html?utm_source=chatgpt.com "HTML Standard, Edition for Web Developers"))

---

# 13. The implementation documents

Phase 0 should produce these documents.

---

## `implementation-plan.md`

Contains:

```text
1. Repository structure
2. Go packages
3. FML parser
4. AST
5. document service
6. revision service
7. annotation service
8. breakpoint service
9. comment service
10. SQLite layer
11. HTTP layer
12. browser runtime
13. local database
14. sync engine
15. replication
```

Each component must state:

```text
inputs
outputs
dependencies
invariants
failure modes
tests
```

---

# `test-strategy.md`

Define four test levels.

### Unit

```text
parser
AST
anchor resolver
revision
diff
validation
```

### Integration

```text
Go + SQLite
revision + annotation
breakpoint + comments
sync + database
```

### Browser

```text
selection
highlighting
editing
breakpoint creation
offline mode
```

### System

```text
server
database
browser
network
replica
backup
restore
```

---

# `architecture.md`

This should contain the final architecture:

```text
Browser
   │
HTTP/SSE
   │
Go
   │
Domain Model
   │
SQLite
   │
optional LiteFS
```

And:

```text
Browser
   │
ForumML runtime
   │
SQLite WASM
   │
OPFS
```

---

# `decisions.md`

Every major architectural choice gets a decision record:

```text
ADR-001: Go
ADR-002: SQLite
ADR-003: FML independent of HTML
ADR-004: AST
ADR-005: immutable revisions
ADR-006: W3C-inspired annotation selectors
ADR-007: revision-based concurrency
ADR-008: SQLite WASM
ADR-009: OPFS
ADR-010: LiteFS optional
ADR-011: server-rendered HTML
ADR-012: Web Components for behavioral components
```

Each ADR:

```text
Context
Decision
Alternatives
Reason
Consequences
Status
```

This prevents the team from repeatedly reopening settled decisions.

---

# 14. Phase 0 implementation sequence

Here is the actual start-to-end sequence I would follow.

```text
DAY 1
│
├── project principles
├── glossary
└── research protocol
│
▼
DAYS 2–4
│
├── FML research
├── HTML parsing research
├── document-model research
└── editor research
│
▼
DAYS 5–7
│
├── FML syntax
├── FML grammar
├── AST
└── validation model
│
▼
DAYS 8–10
│
├── document model
├── identity model
└── serialization model
│
▼
DAYS 11–13
│
├── revision research
├── revision model
└── diff model
│
▼
DAYS 14–17
│
├── annotation research
├── selector model
├── anchor algorithm
└── anchor experiments
│
▼
DAY 18
│
└── breakpoint model
│
▼
DAYS 19–21
│
├── synchronization research
├── operation model
├── conflict model
└── offline model
│
▼
DAYS 22–24
│
├── SQLite
├── SQLite WASM
├── OPFS
├── backup
└── LiteFS
│
▼
DAYS 25–27
│
├── security research
├── threat model
└── security requirements
│
▼
DAYS 28–29
│
├── integrate all specifications
├── identify contradictions
└── resolve open decisions
│
▼
DAY 30
│
├── architecture review
├── conformance plan
├── implementation plan
└── PHASE 0 EXIT
```

With two engineers, much of the research can happen in parallel, but **the final integration/review should still be sequential**.

---

# 15. Phase 0 exit gate

This is the most important part.

Do **not** mark Phase 0 complete because all documents exist.

Phase 0 passes only if:

### FML

```text
✓ grammar exists
✓ AST exists
✓ validation rules exist
✓ extension rules exist
✓ rendering rules exist
✓ versioning exists
```

### Document

```text
✓ node types defined
✓ identity defined
✓ mutation semantics defined
✓ serialization defined
```

### Revision

```text
✓ immutable state defined
✓ parent relationship defined
✓ hashes defined
✓ diff defined
✓ concurrency defined
```

### Annotation

```text
✓ target defined
✓ selectors defined
✓ anchoring defined
✓ re-anchoring defined
✓ orphaning defined
```

### Breakpoint

```text
✓ semantics defined
✓ lifecycle defined
✓ target defined
✓ comment relationship defined
```

### Synchronization

```text
✓ local state defined
✓ operation model defined
✓ idempotency defined
✓ conflict model defined
✓ retry model defined
```

### Storage

```text
✓ SQLite model defined
✓ transactions defined
✓ migrations defined
✓ backup defined
✓ SQLite WASM defined
✓ OPFS fallback defined
✓ LiteFS boundary defined
```

### Security

```text
✓ threat model exists
✓ trust boundaries exist
✓ FML sanitization rules exist
✓ authentication requirements exist
✓ authorization requirements exist
✓ browser security requirements exist
✓ abuse limits exist
```

### Engineering

```text
✓ repository structure defined
✓ test strategy defined
✓ ADRs written
✓ implementation sequence defined
✓ release gates defined
```

---

# 16. The most important Phase 0 artifact: the invariant document

I would add one document that wasn't explicitly in your original list:

```text
docs/00-project/invariants.md
```

This is essential.

It contains rules that **must never be violated by implementation**.

For example:

```text
I-001
Published revisions are immutable.

I-002
The server is the canonical source of truth.

I-003
An annotation must never silently attach to a different passage.

I-004
An ambiguous annotation must become AMBIGUOUS, not resolve arbitrarily.

I-005
A deleted target must produce an ORPHANED annotation/breakpoint.

I-006
FML semantics cannot depend on CSS.

I-007
The standalone SQLite deployment must remain valid.

I-008
LiteFS is an infrastructure layer, not a domain dependency.

I-009
SQLite WASM is a client replica/workspace, not server authority.

I-010
Every mutation has an idempotent identity when synchronization is involved.

I-011
Unknown executable behavior is never allowed through FML.

I-012
A document must remain readable without the enhanced client runtime.
```

This document becomes the **constitution of the platform**.

---

# 17. Research evidence standard

For every research area, don't accept:

> "I read the documentation."

Require three forms of evidence:

### 1. Primary source

Specification/documentation/paper.

### 2. Implementation experiment

A small executable test.

### 3. Engineering conclusion

A written decision.

For example:

```text
Question:
Can SQLite WASM persist locally using OPFS?

Primary source:
SQLite WASM documentation.

Experiment:
Open DB → write → close worker → reload page → read.

Result:
...

Decision:
Use OPFS VFS when available.

Fallback:
Non-persistent/in-memory/local alternative.

Status:
Accepted.
```

That is what "researched" should mean for this project.

---

# 18. Research reference set

These should be your **primary research sources**, not random blog posts.

### FML / browser document technology

[WHATWG HTML Living Standard](https://html.spec.whatwg.org/?utm_source=chatgpt.com)

[WHATWG HTML Parsing Model](https://html.spec.whatwg.org/multipage/parsing.html?utm_source=chatgpt.com)

[WHATWG Custom Elements](https://html.spec.whatwg.org/multipage/custom-elements.html?utm_source=chatgpt.com)

Use these to understand what the browser actually guarantees rather than designing FML around assumptions. ([HTML Living Standard](https://html.spec.whatwg.org/dev/custom-elements.html?utm_source=chatgpt.com "HTML Standard, Edition for Web Developers"))

### Structured editing

[ProseMirror Model](https://github.com/ProseMirror/prosemirror-model?utm_source=chatgpt.com)

[ProseMirror Guide](https://prosemirror.net/docs/guide/?utm_source=chatgpt.com)

Study its schema, node model, positions, transactions and DOM mapping. ([GitHub](https://github.com/ProseMirror/prosemirror-model/blob/master/src/README.md?utm_source=chatgpt.com "prosemirror-model/src/README.md at master · ProseMirror/prosemirror-model · GitHub"))

### Annotation

[W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/?utm_source=chatgpt.com)

This is mandatory reading for your annotation and breakpoint work because it already addresses the problem of attaching information to precise parts of resources. ([W3C](https://www.w3.org/TR/annotation-model/?utm_source=chatgpt.com "Web Annotation Data Model"))

### Revision

[Git Internals — Git Objects](https://git-scm.com/book/en/v2/Git-Internals-Git-Objects?utm_source=chatgpt.com)

Study commits, parents, trees, content identity and object graphs. ([Git SCM](https://git-scm.com/book/en/Git-Internals-Git-Objects?utm_source=chatgpt.com "Git - Git Objects"))

### SQLite

[SQLite Documentation](https://sqlite.org/docs.html?utm_source=chatgpt.com)

[SQLite WAL](https://sqlite.org/wal.html?utm_source=chatgpt.com)

[SQLite FTS5](https://sqlite.org/fts5.html?utm_source=chatgpt.com)

[SQLite Backup API](https://sqlite.org/backup.html?utm_source=chatgpt.com)

### SQLite WASM

[SQLite WASM documentation](https://www.sqlite.org/wasm/doc/trunk/index.md?utm_source=chatgpt.com)

[SQLite WASM persistence / OPFS](https://www.sqlite.org/wasm/doc/trunk/persistence.md?utm_source=chatgpt.com)

SQLite's current WASM documentation specifically covers OPFS persistence and different VFS trade-offs. ([SQLite](https://www.sqlite.org/wasm/doc/trunk/index.md?utm_source=chatgpt.com "sqlite3 WebAssembly & JavaScript Documentation Index"))

### Replication

[LiteFS documentation](https://fly.io/docs/litefs/?utm_source=chatgpt.com)

[LiteFS — How it works](https://fly.io/docs/litefs/how-it-works/?utm_source=chatgpt.com)

[LiteFS backup documentation](https://fly.io/docs/litefs/backup/?utm_source=chatgpt.com)

Pay particular attention to the single-writer and asynchronous-replication model. ([Fly.io](https://fly.io/docs/litefs/how-it-works/?utm_source=chatgpt.com "How LiteFS Works · Fly Docs"))

### Security

[OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/?utm_source=chatgpt.com)

[OWASP ASVS Cheat Sheet Index](https://cheatsheetseries.owasp.org/IndexASVS.html?utm_source=chatgpt.com)

### HTTP

For the transport model, research the current HTTP semantics and streaming mechanisms rather than adopting a framework's conventions.

[IETF RFC 9110 — HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110?utm_source=chatgpt.com)

[WHATWG Server-Sent Events](https://html.spec.whatwg.org/multipage/server-sent-events.html?utm_source=chatgpt.com)

---

# 19. Final Phase 0 deliverable

At the very end, the repository should contain something that looks like this:

```text
docs/
│
├── 00-project/
│   ├── principles.md
│   ├── invariants.md
│   ├── glossary.md
│   ├── architecture.md
│   └── decisions.md
│
├── 01-fml/
│   ├── specification.md
│   ├── grammar.md
│   ├── ast.md
│   ├── validation.md
│   └── extensions.md
│
├── 02-document/
│   └── specification.md
│
├── 03-revision/
│   └── specification.md
│
├── 04-annotation/
│   └── specification.md
│
├── 05-breakpoint/
│   └── specification.md
│
├── 06-sync/
│   └── specification.md
│
├── 07-storage/
│   ├── specification.md
│   ├── sqlite.md
│   ├── sqlite-wasm.md
│   ├── backup.md
│   └── replication.md
│
├── 08-security/
│   └── specification.md
│
├── 09-research/
│   ├── research-log.md
│   ├── bibliography.md
│   └── experiments/
│
└── 10-implementation/
    ├── implementation-plan.md
    ├── test-strategy.md
    ├── conformance.md
    └── phase-0-exit.md
```

And the team should have a **single architecture diagram** that can be understood without looking at the code:

```text
                         FML
                          │
                          ▼
                    FML Parser
                          │
                          ▼
                     FML AST
                          │
                    ┌─────┴─────┐
                    ▼           ▼
               Validator    Renderer
                    │           │
                    ▼           ▼
             Document Model   HTML
                    │           │
       ┌────────────┼───────────┤
       ▼            ▼           ▼
   Revisions    Annotations   Browser
       │            │           │
       │            ▼       TypeScript
       │       Breakpoints       │
       │            │       Web Components
       │            ▼           │
       │        Comments         │
       │                        ▼
       └───────────────► SQLite WASM
                              │
                             OPFS
                              │
                           Sync Queue
                              │
                              ▼
                           Go Server
                              │
                           SQLite
                              │
                         ┌────┴────┐
                         ▼         ▼
                      Backup    LiteFS
                                  │
                           ┌──────┼──────┐
                           ▼      ▼      ▼
                         Node   Node   Node
```

## The Phase 0 completion test

The team should be able to sit down with a blank computer and explain, on paper, exactly what happens when this sequence occurs:

```text
1. User opens an FML entry.
2. Server loads its current revision from SQLite.
3. Server parses/loads the document model.
4. Server renders HTML.
5. Browser receives the document.
6. User highlights a sentence.
7. Client creates an annotation target.
8. User chooses "misinformation."
9. Client sends the annotation operation.
10. Server validates it.
11. SQLite commits it transactionally.
12. Another user opens the same document.
13. They see the annotation.
14. They create a breakpoint.
15. They add a comment.
16. The author edits the sentence.
17. A new immutable revision is created.
18. The anchor resolver finds the annotation.
19. The breakpoint remains attached if the target survives.
20. The user opens history.
21. The system generates a diff.
22. The browser goes offline.
23. SQLite WASM stores a local copy.
24. User creates another comment.
25. The operation enters the sync queue.
26. Browser reconnects.
27. Server receives the operation.
28. Duplicate delivery does not duplicate the comment.
29. Two nodes are running through LiteFS.
30. The write propagates to replicas.
31. The primary fails.
32. The documented recovery process occurs.
33. A backup can restore the database independently.
```

If the team can explain **every one of those steps, the data involved, the invariants being protected, the failure mode, and the tests proving it**, Phase 0 has done its job.

If there are still phrases like **"the framework will handle that," "SQLite will handle that," "the browser should handle that," or "we'll figure that out when we build the editor,"** Phase 0 is not finished.