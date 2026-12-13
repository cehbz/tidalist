"""Pending mark for model-level tests written ahead of their implementation."""

import os
import unittest

# Skips the test unless RUN_PENDING=1, so the suite stays green while it waits for its task.
pending = unittest.skipUnless(os.environ.get("RUN_PENDING") == "1", "pending: set RUN_PENDING=1 to run")
