// SPDX-FileCopyrightText: 2026 Ryofiles contributors
// SPDX-License-Identifier: GPL-3.0-only

// Run many backend operations without flooding the request queue. Send is
// injected so the limit and completion rules can be tested with Node. The
// returned function skips queued items and lets pending replies settle.
function runBatched(items, limit, send, onError, done) {
    if (!items || typeof items !== "object" || typeof items.length !== "number"
        || !items.length) return () => {};
    const list = [];
    for (let i = 0; i < items.length; i++) list.push(items[i]);
    const cap = limit > 0 ? limit : 1;
    let next = 0;
    let active = 0;
    let failed = "";

    function pump() {
        while (active < cap && next < list.length) {
            const item = list[next++];
            active++;
            send(item, function (ok, code, message) {
                active--;
                if (!ok) {
                    const text = message || "Operation failed";
                    if (!failed) failed = text;
                    if (onError) onError(text);
                }
                if (next < list.length)
                    pump();
                else if (active === 0)
                    done(!failed, failed);
            });
        }
    }

    pump();
    return () => { next = list.length; };
}

// Phone storage uses one MTP session, so deleting several items one at a time
// avoids contention and advances the work row after each item completes.
// Transfers that touch phone storage take the same one-at-a-time path.
function concurrencyFor(command, phoneStorage) {
    return command === "deletePhoneItem" || phoneStorage === true ? 1 : 4;
}

if (typeof module !== "undefined" && module.exports) {
    module.exports = { runBatched: runBatched, concurrencyFor: concurrencyFor };
}
