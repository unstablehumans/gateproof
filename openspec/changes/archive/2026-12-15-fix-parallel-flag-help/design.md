# Design

The help renderer derives a message key from the flag name. The two
bundles omit the same key, so comparing their key sets misses the defect.
Supply both translations through the existing lookup. A renderer fallback
would mask missing translations and could show English in Russian help.

Test the actual help line through the CLI with closed input, including
default English, explicit locale selection and both help entry points.
Keep the two guides aligned with that output. Help requires no project,
credentials, network access or assessment.
