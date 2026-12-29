# Classification

Classification is how Clonopher decides *what* to do with a payload beyond
picking a directory: which criteria apply and which actions they trigger.

## Classifiers

A classifier is a `.cls.yaml` file in `<config dir>/classifiers/`. It holds:

- `instructions` — what this classifier judges (asked to Jev as a question),
- `brief` — a short label Jev sees when selecting relevant classifiers,
- `criteria` — named decision outcomes, each bound to an action by title,
- `generate` — optional LLM prompt overrides for the two generative steps
  (describing an existing directory, proposing a new one).

There is always a built-in `Default` classifier; a user-defined `Default` in
config replaces it.

## Flow

1. **Selection**: Jev receives the payload's working state (current
   directory, target file, representative files, child directories) plus the
   briefs of all classifiers, and picks the relevant ones
   (`selecting_classifiers`).
2. **Questions**: each selected classifier's instructions become Jev
   questions; answers map to criteria.
3. **Actions**: each chosen criterion triggers its bound action instance
   (from `<config dir>/actions/*.act.yaml`), e.g. copy, move, notify.

## Oversized sets

Jev requests are capped by the provider's `question_limit` / `criteria_limit`
(defaults exist per provider). When a set is too large, Clonopher splits it
losslessly (sorted keys, nothing dropped) and reduces in rounds using
anchor-relative scores, keeping the top-K globally rather than per batch.

## Customization

See [development/extending-clonopher.md](../development/extending-clonopher.md)
for writing classifiers and actions.
