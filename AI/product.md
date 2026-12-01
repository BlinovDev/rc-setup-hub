# Shared enduring product rules

This backend document owns shared RC Setup Hub business rules. The separate
[frontend product](https://github.com/BlinovDev/rc-setup-hub-fe/blob/main/AI/product.md)
owns client interaction rules; transport details belong to [API](api.md)/OpenAPI.
Change this file only for an enduring product-rule change, per [workflow](workflow.md).

## Identity, catalog and setups

- RC drift setups only; Google sign-in; stable Google subject identifies a user.
  Users have unique case-insensitive nicknames/emails and optional avatars.
- The backend owns HttpOnly sessions and authorization; no client auth tokens.
  Compact public search exposes application UUID, nickname/avatar, never email or
  provider identity. Profile detail also exposes validated optional social links,
  membership date and only the current approved-public setup count. Nickname discovery excludes the caller; no email search.
- Admin is an environment email allowlist, not a database role. Backend-rendered
  admin manages brands/models and minimal statistics/users; ordinary users cannot.
- Active brands/models are selectable. A model's brand is immutable on edit.
  Names are trimmed, case-insensitively unique (models within brand); Custom is a
  client option, never a catalog row. NULL chassis means custom/unlisted/unspecified.
  Existing setups retain historical display for inactive catalog entries.
- Chassis models have optional admin-owned motor position: front, rear or unspecified.
  Existing/custom models are never inferred or backfilled. Explore can narrow by the
  current catalog position; explicit filters exclude unspecified/custom chassis and
  preserve authorization/moderation. Model edits apply to all linked setups immediately;
  user motor relocations have no per-setup override.
- Owners CRUD setups: title, optional chassis, visibility, structured schema-v1
  suspension/shocks/electronics/rear differential, optional notes and timestamps.
  Only owners write.
  Optional numbers preserve unknown versus explicit zero; supplied data replaces
  the whole technical document. Unsupported versions must not be silently reinterpreted.

## Driver profile details

Owners may add/change/clear Instagram, TikTok and YouTube profile links. Only safe
HTTPS platform URLs are public. Custom uploaded avatars are account media independent
of setup photos: normalized center square, then Google fallback, then neutral client
placeholder. Account edits and avatar replacement/removal are owner-only. Public
membership date derives from user creation; public setup count excludes private,
friends-only, pending and rejected rows for every viewer. No bio or extra statistics.

## Visibility and friendship

| Viewer | Public | Friends | Private |
| --- | --- | --- | --- |
| Guest | Approved only | Deny | Deny |
| Owner | Read | Read | Read |
| Accepted friend | Read | Read | Deny |
| Other / pending friend | Approved only | Deny | Deny |

Moderation is separate from visibility: new setups at every visibility start
`pending`; only public pending rows enter the admin review queue. Existing public
setups are migrated as `approved`. Public pending/rejected setups remain readable
by owners and accepted friends, including detail, comparison and protected media.
Admin allowlist sessions have explicit `/admin/moderation` preview/photo routes
for currently public submissions; friends/private setups are not review previews.
Being an admin never bypasses visibility on normal API URLs. Public discovery,
search and public profile summaries include only approved public setups.

Approve/Reject consume the exact preview update timestamp, record reviewer/time,
and reject stale or concurrent decisions. Photo insert/delete/replacement, cover
change and crop/frame change atomically reset status to pending, clear reviewer/time
and advance the setup update timestamp. This also applies while friends/private,
so hiding, editing photos and republishing cannot reuse approval. Failed mutations,
identical upload retries, same-cover requests and unchanged crop retries preserve
approval. Text, chassis, notes and technical-data edits preserve moderation state
but invalidate stale review forms. Approval survives visibility-only toggles when
photos are unchanged. A rejected setup stays rejected on text edits; photo changes
resubmit it as pending. Moving a rejected setup away from public and back also
resubmits as pending, never approved. No rejection messages or reporting workflow.
The first 100 pending public rows are reviewed oldest-update first; deciding them
reveals subsequent rows.

Discovery returns approved public setups only, even for owners/friends. Owner lists show all;
profile lists return only backend-authorized items. Inaccessible and missing detail
are indistinguishable. Reads do not grant modification rights. Explore is public;
safe owner profiles show nickname/avatar and public setups without hidden counts.
Only public setup pages are index-eligible; login is prompted for protected actions.

Comparison selects and reads exactly two distinct setups from the same visibility
matrix across all owners. Selection is paginated and rechecks current access; both
comparison sides are authorized together or neither is returned. Different/historical
and custom chassis are allowed. Reads preserve all optional technical data and notes,
including explicit zero versus unknown, without saving a comparison or granting clone
or mutation permissions. Explore remains public-only.

There is one pending/accepted relationship per unordered user pair; no self-friendship.
Only the pending addressee accepts. Requester cancels, addressee rejects, either
accepted participant removes. Pending grants nothing; removal revokes friends access.

## Independent setup clones

Authenticated users may clone only currently approved public setups, including
own public setups; friends/private and pending/rejected public sources never
qualify. The mutation holds the source row through commit, copies original
schema-v1 technical JSONB, historical chassis references and notes, and preserves
zero/null/precision. No photos, cover, review metadata or media are copied. The new
setup belongs to the caller and starts private/pending. Truncate the base title
to 143 Unicode characters and append ` (Copy)`.

A caller-scoped UUID request receipt prevents duplicates, including concurrent
retries. Distinct deliberate request IDs create independent copies. Replays still
require source eligibility; a request reused for another source or a deleted copy
conflicts. Lineage is a nullable self-FK with ON DELETE SET NULL; source changes
never mutate the copy. Only expose the lineage UUID while the source is approved
public, a conservative subset of readable sources; no hidden source metadata.

## Optional arm spacing

Each axle/arm independently has optional top/lower totals ahead of/behind the arm
in vehicle direction, in mm, symmetric left/right. Finite nonnegative numbers retain
zero/precision; either side can be unknown. Empty blocks/parents are omitted. No
chassis defaults, asymmetry, shim calculator or schema-v1 backfill. Removal uses full
technical-data replacement; unrelated edits preserve spacing and other measurements.

## Optional photos and framing

- Zero to ten photos separate from technical JSONB. Owner uploads/cover/delete/crop
  only. Stable creation-time/UUID order, no captions/manual sorting. First upload is
  cover; deleting cover selects oldest remaining; empty gallery has no cover.
- Save the setup once before upload; failed uploads retain it and successful photos.
  Explicit retries reuse a UUID request_id and identical bytes. Technical edits do
  not change photos; image mutations persist independently.
- Gallery/full/thumbnail reads require current setup visibility; guests see public only.
  Visibility/friendship changes revoke later reads of known URLs. Private no-store
  media is not a public static asset; already downloaded copies cannot be revoked.
- Content-based JPEG/JPG, PNG, WebP and HEVC HEIC/HEIF still images only: at most
  25 MiB and 50 megapixels. GIF/AVIF/BMP/TIFF/SVG/video are unsupported. First frame,
  normalized orientation, stripped metadata, white transparency, JPEG full <=2400px
  and thumbnail <=640px; no upscaling. Only processed images are stored privately.
- Full images retain natural aspect and bytes across thumbnail edits. New thumbnails
  are centered squares. Owners adjust/reset an integer square in normalized full
  pixels; revision conflicts prevent stale overwrite. Failed/cancelled edits preserve
  the saved frame. Legacy photos need no backfill/re-upload; old crops may be NULL.
- Gallery and joined list/detail cover projections carry crop/revision. No per-item
  metadata queries. A frontend placeholder is not a stored photo or count entry.
- Rejections distinguish format/decoding, bytes, pixels and count. Resource termination
  and timeouts are server failures; safe diagnostics never expose native stderr/EXIF.

## Scope boundaries

Do not add by assumption: other disciplines, comments/likes/ratings/favorites,
chat/notifications/teams, setup history, arbitrary attachments, user-created chassis
catalog entries, normalized electronics/shock catalogs, offline synchronization or
native-mobile-specific backend behavior. New scope needs explicit requirements and
any changed [accepted decision](decisions.md), not an old roadmap phase.

## Gearing

A setup can record pinion and spur teeth and its transmission reduction. Stock
takes an admin-maintained chassis ratio at configuration time. Custom accepts a
driver-entered ratio. Advanced uses the explicit catalog layout and stores the
actual gear pairs. The effective ratio lives on the setup, follows its access
rules, and survives ordinary edits and cloning. Changing the chassis or
explicitly refreshing Stock resolves the current defaults. Final Drive Ratio
is derived from saved values and is unavailable if an input is unknown.

The supported MST three-stage layout uses Gear A / Gear B, Tail Gear A / Tail
Gear B, and Big Bevel / Small Bevel, with no additional fixed reduction.
See the [FRX RS assembly instructions and chart (pp. 9–12)](https://www.rc-mst.com/_upload/down_item_img/202410210442332a.pdf#page=12),
[FRX S PRO assembly instructions and chart (pp. 9–11)](https://www.rc-mst.com/_upload/down_item_img/202506260405262a.pdf#page=11)
and [MRX GT V1.5 manual and chart (p. 27)](https://www.rc-mst.com/_upload/down_item_img/202311070842072a.pdf#page=9).
With 48T spur, 22T pinion, 30/28 gearbox and 38/19 tail, the 40/13 bevel pair
gives 6.5934065934 internally and 14.3856143856 overall. The 42/11 pair gives
8.1818181818 internally and 17.8512396694 overall. MST's chart lists 14.38 and
17.84 respectively. The [FRX RS setup sheet (p. 30)](https://www.rc-mst.com/_upload/down_item_img/202410210443062a.pdf#page=12)
prints 14.38 beside the 42/11 configuration, inconsistent with the assembly
and chart. Use the actual tooth counts and full precision for calculations.
Catalog data is entered explicitly. Other variants require verification before
assigning a layout or factory values.
