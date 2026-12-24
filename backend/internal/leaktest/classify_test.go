package leaktest

import (
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/campaignpackage/v1/campaignpackagev1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1/campaignsv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/identity/v1/identityv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1/mapsv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/notes/v1/notesv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/progression/v1/progressionv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1/rulesv1connect"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/system/v1/systemv1connect"
)

// Every procedure of the API is in exactly one of three places (TestEveryProcedureIsClassified
// fails otherwise, so a new RPC must be classified to pass):
//
//   - the table of reads (reads_test.go): every call that returns data, asked of every person;
//
//   - the table of reads after the session (readsAfterTheSession, below);
//
//   - this table of the rest, each with a class and the reason:
//
//     masterWrite       only the master may call it. A player is answered permission_denied; a
//     pending member and a stranger, not_found, as for any campaign call. Nothing
//     in the request changes that, and no refusal says what the request aimed at.
//     masterWriteHidden only the master may call it, and a player is answered not_found: the
//     thing must not be known to exist (the reason of each group is on its line).
//     Everyone else gets the answers of masterWrite.
//     playerAction      a member may call it for their own character, notes or turn. The
//     scripted actions (actions_test.go) and the probe aim it at what is hidden and
//     check the answers.
//     signedInCall      anyone signed in may call it (CreateCampaign, AcceptInvite, ClaimCharacter).
//     The probe calls it and inspects the answers for leaks; it requires only
//     unauthenticated of the signed-out caller.
//     notACampaignCall  nothing of a campaign: the caller's own account, the server's version.
//     streamed          the live stream: stream_test.go.
//
// To classify a new RPC, add one line. If it is a read, add a row to `reads` instead.
type class int

const (
	masterWrite class = iota + 1
	masterWriteHidden
	playerAction
	signedInCall
	notACampaignCall
	streamed
)

// unbuilt are the procedures that answer `unimplemented` for now. The probe does not take that answer (HTTP 501) for the server
// failing; a procedure leaves this list when it is built.
var unbuilt = map[string]bool{}

type classified struct {
	class class
	why   string
}

// masterOnlyWhy is the reason of every masterWrite: the .proto says "Only the master may call it".
const masterOnlyWhy = "only the master may call it (see the .proto comment)"

// The reasons of the masterWriteHidden groups.
const (
	dungeonHiddenWhy   = "requireDungeonMaster answers a player \"map not found\": a player never learns that the master is generating a dungeon"
	imagesHiddenWhy    = "requireGenerationMaster answers a player not_found: nothing tells a player that the campaign generates images"
	encounterHiddenWhy = "requireBuilder answers a player not_found: neither the builder nor the saved encounters are known to exist (RN-10)"
	revivifyHiddenWhy  = "the role is checked first and a player gets \"revivify request not found\": a player is not told that a request waits for the master"
)

// conditionsWhy is the reason of the playerAction of SetCombatantConditions.
const conditionsWhy = "the conditions are the master's, and the combatant's owner ends their own concentration through it"

var notReads = map[string]classified{
	campaignpackagev1connect.CampaignPackageServiceBeginCampaignImportProcedure:      {notACampaignCall, "starts the caller's own upload; it names no campaign"},
	campaignpackagev1connect.CampaignPackageServiceCancelCampaignExportProcedure:     {masterWrite, masterOnlyWhy},
	campaignpackagev1connect.CampaignPackageServiceCancelCampaignImportProcedure:     {notACampaignCall, "the caller's own upload; it names no campaign"},
	campaignpackagev1connect.CampaignPackageServiceCreateCampaignFromImportProcedure: {notACampaignCall, "makes a campaign whose master is the caller"},
	campaignpackagev1connect.CampaignPackageServiceGetCampaignImportProcedure:        {notACampaignCall, "the caller's own upload; it names no campaign"},
	campaignpackagev1connect.CampaignPackageServicePreviewCampaignImportProcedure:    {notACampaignCall, "reads the caller's own upload; it names no campaign"},
	campaignsv1connect.CampaignDocumentServiceUpdateCampaignDocumentProcedure:        {masterWrite, masterOnlyWhy},
	// The campaign package: exporting is the master's; importing makes a campaign of the caller's own.
	campaignpackagev1connect.CampaignPackageServiceStartCampaignExportProcedure: {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceAcceptInviteProcedure:                     {signedInCall, "anyone with an invite token may accept it; the answer is the campaign's id and name"},
	campaignsv1connect.CampaignServiceCreateCampaignProcedure:                   {signedInCall, "anyone may start a campaign of their own"},
	campaignsv1connect.CampaignServiceCreateInviteProcedure:                     {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceRemovePendingMemberProcedure:              {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceRevokeInviteProcedure:                     {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceSetCampaignDiceModeProcedure:              {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceSetCampaignXpModeProcedure:                {masterWrite, masterOnlyWhy},
	campaignsv1connect.CampaignServiceSetMyDicePreferenceProcedure:              {playerAction, "a member sets their own preference"},
	campaignsv1connect.CampaignServiceSetTableRulesProcedure:                    {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceAdjustCreatureHitPointsProcedure:        {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceApproveCharacterProcedure:               {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceClaimCharacterProcedure:                 {signedInCall, "a signed-in person with a working link takes the reserved character it is for; every link that does not work gets the same refusal"},
	charactersv1connect.CharacterServiceCreateCharacterProcedure:                {playerAction, "a player (or a pending member) makes their own character"},
	charactersv1connect.CharacterServiceCreateClaimLinkProcedure:                {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceCreateNpcFromCreatureProcedure:          {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceCompleteCharacterChoicesProcedure:       {playerAction, "a player completes the choices their own locked sheet left open; the answer is their character"},
	charactersv1connect.CharacterServiceDeleteReservedCharacterProcedure:        {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceDismissCreatureProcedure:                {playerAction, "a player dismisses their own creature"},
	charactersv1connect.CharacterServiceGiveCreatureProcedure:                   {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceLevelUpCharacterProcedure:               {playerAction, "a player levels their own character"},
	charactersv1connect.CharacterServiceMarkCharacterDeadProcedure:              {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServicePreviewCharacterProcedure:               {playerAction, "a player previews the sheet they are making or editing; the checks are the save's"},
	charactersv1connect.InfusionServiceEndInfusionProcedure:                     {playerAction, "a player ends an infusion of their own character"},
	charactersv1connect.InfusionServiceInfuseItemProcedure:                      {playerAction, "a player puts an infusion on the gear or an object of their own character"},
	charactersv1connect.InfusionServiceMoveInfusionProcedure:                    {playerAction, "a player moves an infusion of their own character to another item"},
	charactersv1connect.CharacterServicePreviewLevelUpProcedure:                 {playerAction, "a player previews their own level-up"},
	charactersv1connect.CharacterServiceRejectCharacterProcedure:                {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceRenameCreatureProcedure:                 {playerAction, "a player renames their own creature"},
	charactersv1connect.CharacterServiceRequestCharacterChangesProcedure:        {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceResubmitCharacterProcedure:              {playerAction, "a pending member sends their own pending character again; anyone else gets not_found"},
	charactersv1connect.CharacterServiceReturnCharacterToReserveProcedure:       {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceReviveCharacterProcedure:                {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceRevokeClaimLinkProcedure:                {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceRollAbilityScoresProcedure:              {playerAction, "a player rolls the scores of their next character"},
	charactersv1connect.CharacterServiceRollLevelUpHitPointsProcedure:           {playerAction, "a player rolls their own level-up hit die"},
	charactersv1connect.CharacterServiceSetAttunementProcedure:                  {playerAction, "a player attunes and ends the attunement of their own magic items"},
	charactersv1connect.CharacterServiceSetPreparedSpellsProcedure:              {playerAction, "a player changes the spells their own character has prepared after a long rest"},
	charactersv1connect.CharacterServiceSetEquippedProcedure:                    {playerAction, "a player equips and stows their own gear"},
	charactersv1connect.CharacterServiceSetDailyChoiceProcedure:                 {playerAction, "a player picks the skill or tool of their own daily choice"},
	charactersv1connect.CharacterServiceSetCuttingWordsProcedure:                {playerAction, "a player changes the Cutting Words settings of their own bard"},
	charactersv1connect.CharacterServiceSetStoryEditingProcedure:                {masterWrite, masterOnlyWhy},
	charactersv1connect.CharacterServiceUpdateCharacterProcedure:                {playerAction, "a player edits their own sheet"},
	charactersv1connect.CharacterServiceUpdateCharacterStoryProcedure:           {playerAction, "a player edits their own story"},
	charactersv1connect.CharacterServiceUpdateMasterNotesProcedure:              {masterWrite, masterOnlyWhy},
	identityv1connect.IdentityServiceCountOtherSessionsProcedure:                {notACampaignCall, "a count of the caller's own other sessions: nothing of a campaign"},
	identityv1connect.IdentityServiceGetMeProcedure:                             {notACampaignCall, "the caller's own account: nothing of a campaign"},
	identityv1connect.IdentityServiceSignOutOtherSessionsProcedure:              {notACampaignCall, "ends the caller's own other sessions"},
	identityv1connect.IdentityServiceSignOutProcedure:                           {notACampaignCall, "the caller's own session"},
	identityv1connect.IdentityServiceUpdateProfileProcedure:                     {notACampaignCall, "the caller's own profile"},
	mapsv1connect.DungeonServiceCreateDungeonMapProcedure:                       {masterWriteHidden, dungeonHiddenWhy},
	mapsv1connect.DungeonServicePlaceDungeonSceneProcedure:                      {masterWriteHidden, dungeonHiddenWhy},
	mapsv1connect.DungeonServiceRedrawDungeonMapProcedure:                       {masterWriteHidden, dungeonHiddenWhy},
	mapsv1connect.GalleryServiceDeleteGalleryImageProcedure:                     {masterWrite, masterOnlyWhy},
	mapsv1connect.GalleryServiceRenameGalleryImageProcedure:                     {masterWrite, masterOnlyWhy},
	mapsv1connect.ImageGenerationServiceCancelImageGenerationProcedure:          {masterWriteHidden, imagesHiddenWhy},
	mapsv1connect.ImageGenerationServiceEditGeneratedImageProcedure:             {masterWriteHidden, imagesHiddenWhy},
	mapsv1connect.ImageGenerationServiceGenerateMapImageProcedure:               {masterWriteHidden, imagesHiddenWhy},
	mapsv1connect.ImageGenerationServiceGenerateSceneImageProcedure:             {masterWriteHidden, imagesHiddenWhy},
	mapsv1connect.ImageGenerationServiceUseGeneratedImageAsMapImageProcedure:    {masterWriteHidden, imagesHiddenWhy},
	mapsv1connect.MapServiceAddSceneActionProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceAddSceneClueProcedure:                               {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceCreateMapPointProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceCreateMapProcedure:                                  {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceDeleteMapPointProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceDeleteMapProcedure:                                  {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceDisarmTrapProcedure:                                 {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceForgetMapVisionProcedure:                            {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceMarkTreasureFoundProcedure:                          {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceMoveSceneActionProcedure:                            {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceMoveSceneClueProcedure:                              {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServicePaintMapCellsProcedure:                              {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServicePlaceMapTokenProcedure:                              {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceRemoveMapTokenProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceRemoveSceneActionProcedure:                          {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetSceneImagesProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceRemoveSceneClueProcedure:                            {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceRevealSceneClueProcedure:                            {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceRevealTrapProcedure:                                 {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapFogProcedure:                                  {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapGridProcedure:                                 {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapPointRevealedProcedure:                        {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapRevealedProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapTokenHiddenProcedure:                          {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceSetMapPlayersMoveProcedure:                          {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServicePutPartyOnMapProcedure:                              {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceMoveMapTokensProcedure:                              {playerAction, "a player moves their own character's token alone, when the master allowed it on the map: any other character, or several, is refused the same way whatever exists, and the reason a move stopped is told only for a square they know (move_tokens_test.go in maps)"},
	mapsv1connect.MapServiceUnmarkTreasureFoundProcedure:                        {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceUpdateMapPointProcedure:                             {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceUpdateMapProcedure:                                  {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceUpdateSceneActionProcedure:                          {masterWrite, masterOnlyWhy},
	mapsv1connect.MapServiceUpdateSceneClueProcedure:                            {masterWrite, masterOnlyWhy},
	mapsv1connect.TreasureServicePlaceTreasureProcedure:                         {masterWriteHidden, dungeonHiddenWhy},
	notesv1connect.NotesServiceCreateNoteProcedure:                              {playerAction, "a player writes their own note"},
	notesv1connect.NotesServiceDeleteNoteProcedure:                              {playerAction, "a player deletes their own note"},
	notesv1connect.NotesServiceUpdateNoteProcedure:                              {playerAction, "a player edits their own note"},
	playv1connect.FeatureServiceUseFeatureProcedure:                             {playerAction, "a player uses a feature of their own combatant, aimed at creatures they see; the master any"},
	playv1connect.CastingServiceAbandonCastProcedure:                            {playerAction, "a player gives up the casting of their own character; the master any"},
	playv1connect.CastingServiceCastSpellOutsideCombatProcedure:                 {playerAction, "a player casts for their own character; only the master casts for an NPC"},
	playv1connect.CastingServiceConfirmCastTimePassedProcedure:                  {masterWrite, masterOnlyWhy},
	playv1connect.CastingServiceEndActiveSpellProcedure:                         {playerAction, "a player ends a spell of their own character; the master any"},
	playv1connect.ChargesServiceDawnProcedure:                                   {masterWrite, masterOnlyWhy},
	playv1connect.ChargesServiceRecoverAmmunitionProcedure:                      {playerAction, "a player takes back the ammunition their own character fired in its last combat; the master any"},
	playv1connect.ChargesServiceRollLastChargeProcedure:                         {playerAction, "a player rolls the d20 of the last charge of an item of their own character; the master any"},
	playv1connect.ChargesServiceSetAmmunitionProcedure:                          {playerAction, "a player sets the ammunition of their own character while the sheet is open to editing; the master any time"},
	playv1connect.ChargesServiceSetChargesProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.ChargesServiceSpendChargesProcedure:                           {playerAction, "a player spends the charges of an item of their own character; the master any"},
	playv1connect.ChargesServiceUseConsumableProcedure:                          {playerAction, "a player uses up a consumable of their own character, for itself or for another character; the master any"},
	playv1connect.FavorServiceGrantFavorProcedure:                               {masterWrite, masterOnlyWhy},
	playv1connect.FavorServiceAnswerFavorPassProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.FavorServiceCancelFavorPassProcedure:                          {playerAction, "the giver's player gives up the pending ask of their own character (the master and another player get not_found)"},
	playv1connect.FavorServiceAnswerFavorRefundProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.FavorServicePassFavorProcedure:                                {playerAction, "the holder's player asks to pass the Inspiration of their own character to another player character (the master answers it)"},
	playv1connect.LastingEffectServiceAdvanceGameTimeProcedure:                  {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceAddCharacterEffectProcedure:               {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceAddLastingEffectProcedure:                 {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceChangeLastingEffectDurationProcedure:      {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceEndLastingEffectProcedure:                 {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceLowerExhaustionProcedure:                  {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceRemoveEffectTargetProcedure:               {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceRollEffectSaveProcedure:                   {playerAction, "a player rolls (or hands to the master) the end-of-turn saving throw of their own combatant's effect; the master rolls the NPCs'"},
	playv1connect.LastingEffectServiceSetExhaustionProcedure:                    {masterWrite, masterOnlyWhy},
	playv1connect.LastingEffectServiceSetLastingEffectVisibilityProcedure:       {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceAddCombatantsProcedure:                           {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceAddMonstersProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceAdjustCombatantHitPointsProcedure:                {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceAnswerReactionProcedure:                          {playerAction, "a player answers the reaction window of their own combatant; the master answers the NPCs' (PM-04)"},
	playv1connect.CombatServiceMarkReactionRollingProcedure:                     {playerAction, "a player marks the reaction window of their own combatant as being rolled; the master only begins the wait of a READIED window (never marks or clears), and is refused otherwise"},
	playv1connect.CombatServiceApplyPendingDamageProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceBeginCombatProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceAnswerRageEndProcedure:                           {playerAction, "a player answers the rage-end question of their own combatant"},
	playv1connect.CombatServiceAnswerRollModeRequestProcedure:                   {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceCancelRollModeRequestProcedure:                   {playerAction, "a player takes back a request of their own combatant"},
	playv1connect.CombatServiceCastSpellProcedure:                               {playerAction, "a player casts with their own combatant"},
	playv1connect.CombatServiceConfirmDeathProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceDeclineOpportunityProcedure:                      {playerAction, "a player declines an opportunity attack of their own combatant"},
	playv1connect.CombatServiceDeclineReactionProcedure:                         {playerAction, "a player declines a reaction of their own combatant"},
	playv1connect.CombatServiceDiscardPendingDamageProcedure:                    {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceEndCombatEffectProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceEndConcentrationProcedure:                        {playerAction, "a player ends their own concentration"},
	playv1connect.CombatServiceEndEncounterProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceEndRageProcedure:                                 {playerAction, "a player ends the rage of their own combatant"},
	playv1connect.CombatServiceUseHitRiderProcedure:                             {playerAction, "a monk's player answers the rider offer of their own combatant (Open Hand technique, Stunning Strike); the master may too"},
	playv1connect.CombatServiceUseCreatureActionProcedure:                       {playerAction, "a player uses an action of text of the creature their bonus action commands; any other creature is the master's"},
	playv1connect.CombatServiceSpendLegendaryActionProcedure:                    {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceEndTurnProcedure:                                 {playerAction, "a player ends their own turn"},
	playv1connect.CombatServiceMoveCombatantProcedure:                           {playerAction, "a player moves their own combatant"},
	playv1connect.CombatServiceOfferOpportunityProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceEndSpellZoneProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceMoveSpellZoneProcedure:                           {playerAction, "a player moves the area their own combatant's spell keeps on the map: a zone of a hidden caster is not found for them (zones_hidden_test.go in play)"},
	playv1connect.CombatServicePreviewSpellAreaProcedure:                        {playerAction, "a player previews the area of their own combatant's spell: only what they see (areaspell_test.go)"},
	playv1connect.CombatServiceRemoveCombatantProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceRemoveDamagePartProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceRequestRollModeProcedure:                         {playerAction, "a player asks the master for a better mode on an attack of their own combatant"},
	playv1connect.CombatServiceResolveConcentrationSaveProcedure:                {playerAction, "a player rolls (or hands to the master) the concentration save of their own combatant (PM-04)"},
	playv1connect.CombatServiceResolveHiddenRevealProcedure:                     {masterWrite, "only the master answers; a player gets the same refusal for any id (RN-10)"},
	playv1connect.CombatServiceRollAttackProcedure:                              {playerAction, "a player attacks with their own combatant"},
	playv1connect.CombatServiceRollDamageProcedure:                              {playerAction, "a player rolls the damage of their own attack"},
	playv1connect.CombatServiceRollDeathSaveProcedure:                           {playerAction, "a player rolls the death save of their own character"},
	playv1connect.CombatServiceSetCombatantConditionsProcedure:                  {playerAction, conditionsWhy},
	playv1connect.CombatServiceSetCombatantCoverProcedure:                       {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetCombatantHiddenProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetMonsterReactionModeProcedure:                  {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetSunlightProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceMountCombatantProcedure:                          {playerAction, "a player mounts their own rider on a willing mount on its turn; the master any"},
	playv1connect.CombatServiceDismountCombatantProcedure:                       {playerAction, "a player dismounts their own rider on its turn; the master any"},
	playv1connect.CombatServiceRollMountSaveProcedure:                           {playerAction, "a player rolls the Dexterity save of their own rider that owes it to stay on its mount, or the master rolls it for any rider; another player is refused and an unseen rider is not found (RN-10)"},
	playv1connect.CombatServiceSetCombatantMountProcedure:                       {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetCombatantSideProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetConcentrationNameSeenProcedure:                {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSetInitiativeOrderProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSkipOpportunityProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSpendMovementProcedure:                           {playerAction, "a player spends their own movement"},
	playv1connect.CombatServiceStandUpProcedure:                                 {playerAction, "a player stands up their own prone combatant on its turn; the master any"},
	playv1connect.CombatServiceStartEncounterProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceSubmitInitiativeProcedure:                        {playerAction, "a player rolls their own initiative"},
	playv1connect.CombatServiceTakeActionProcedure:                              {playerAction, "a player takes an action with their own combatant"},
	playv1connect.CombatServiceUndoLastActionProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.CombatServiceUseReactionProcedure:                             {playerAction, "a player answers a reaction prompt of their own combatant"},
	playv1connect.CombatServiceWithdrawOpportunityProcedure:                     {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceClearHelpProcedure:                              {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceCloseContestProcedure:                           {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceCloseGroupCheckProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceHelpProcedure:                                   {playerAction, "a player helps with their own combatant on its turn; the master with any"},
	playv1connect.ContestServiceHideProcedure:                                   {playerAction, "a player hides their own combatant on its turn; the master any: what the creatures notice is the master's to decide (ResolveHide)"},
	playv1connect.ContestServiceRevealHiderProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceReleaseGrappleProcedure:                         {playerAction, "a player lets go of the creature their own combatant holds; the master any"},
	playv1connect.ContestServiceRequestGroupCheckProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceResolveHideProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceResolveShoveProcedure:                           {playerAction, "the player whose combatant won a shove chooses what it does; the master any"},
	playv1connect.ContestServiceRespondContestProcedure:                         {playerAction, "a player answers the contest of their own combatant (or leaves the roll to the master); the master answers the NPCs'"},
	playv1connect.ContestServiceRollForPlayerProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceRollGroupCheckProcedure:                         {playerAction, "a player rolls the group check for their own character, once"},
	playv1connect.ContestServiceSetSurprisedProcedure:                           {masterWrite, masterOnlyWhy},
	playv1connect.ContestServiceStartContestProcedure:                           {playerAction, "a player starts a grapple, a shove or an escape with their own combatant on its turn; only the master starts a grapple with a fixed escape DC"},
	playv1connect.EncounterServiceClearBattleEncounterProcedure:                 {masterWriteHidden, encounterHiddenWhy},
	playv1connect.EncounterServiceSaveBattleEncounterProcedure:                  {masterWriteHidden, encounterHiddenWhy},
	playv1connect.PlayServiceAdjustCharacterVitalsProcedure:                     {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceNudgePlayerProcedure:                               {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceApplyTrapDamageProcedure:                           {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceAssumeWildShapeProcedure:                           {playerAction, "a player turns their own druid into a beast"},
	playv1connect.PlayServiceCastSummonProcedure:                                {playerAction, "a player summons for their own character"},
	playv1connect.PlayServiceCloseSceneProcedure:                                {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceDiscardTrapDamageProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceEndGameSessionProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceFireTrapProcedure:                                  {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceGrantSceneAttemptProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceRollNpcCheckProcedure:                              {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSkipNpcCheckAsksProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceLeaveWildShapeProcedure:                            {playerAction, "a player leaves their own Wild Shape"},
	playv1connect.PlayServiceOpenSceneProcedure:                                 {masterWrite, masterOnlyWhy},
	playv1connect.PlayServicePutOnStageProcedure:                                {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceRollFreeDiceProcedure:                              {playerAction, "a member rolls dice with no character and no game rule; only the master may keep a roll to himself, and that roll reaches no player (RN-10): the free roll tests aim at it"},
	playv1connect.PlayServiceSendSessionMessageProcedure:                        {playerAction, "a member speaks as their own character, or out of character; only the master chooses readers or attaches an image (RN-36): the conversation tests aim it at what is hidden"},
	playv1connect.PlayServiceSignalMasterTypingProcedure:                        {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetCurrentMapProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceJoinSceneProcedure:                                 {playerAction, "a player joins the open scene when the master lets players join; aimed at a scene they are out of, with the switch off, it answers as no scene"},
	playv1connect.PlayServiceSetScenePlayersMayJoinProcedure:                    {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetSceneAudienceProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetShownImageProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetShownImageAudienceProcedure:                     {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetSpeakerProcedure:                                {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceSetStageNpcHiddenProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceStartFamiliarSightProcedure:                        {playerAction, "a player looks through their own familiar"},
	playv1connect.PlayServiceStartGameSessionProcedure:                          {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceStopFamiliarSightProcedure:                         {playerAction, "a player stops looking through their own familiar"},
	playv1connect.PlayServiceTakeBackLeftImageProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceTakeOffStageProcedure:                              {masterWrite, masterOnlyWhy},
	playv1connect.PlayServiceWatchGameSessionProcedure:                          {streamed, "the stream test (stream_test.go)"},
	playv1connect.PuzzleServiceArchivePuzzleProcedure:                           {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceClosePuzzleProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceCreatePuzzleProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServicePlayPuzzleSequenceProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServicePreviewPuzzleCipherProcedure:                     {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServicePreviewPuzzleStartProcedure:                      {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceReleaseNextPuzzleHintProcedure:                   {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceReseedPuzzleProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceResetPuzzleProcedure:                             {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceShowPuzzleProcedure:                              {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceUnarchivePuzzleProcedure:                         {masterWrite, masterOnlyWhy},
	playv1connect.PuzzleServiceUpdatePuzzleProcedure:                            {masterWrite, masterOnlyWhy},
	playv1connect.ResourceServiceAnswerBardicInspirationProcedure:               {playerAction, "a player answers the question of their own held roll"},
	playv1connect.ResourceServiceAnswerHeldRollProcedure:                        {playerAction, "a player (or the master) answers the question of a held roll they may answer; any other caller is told the hold is not found"},
	playv1connect.ResourceServiceAnswerLuckyProcedure:                           {playerAction, "a halfling's player answers the Lucky question of their own held roll"},
	playv1connect.ResourceServiceAnswerOutsideInspirationProcedure:              {playerAction, "a player answers the question of a roll of their own character, out of a combat"},
	playv1connect.ResourceServiceAnswerOutsideLuckyProcedure:                    {playerAction, "a halfling's player answers the Lucky question of a roll of their own character that is not a weapon attack"},
	playv1connect.ResourceServiceConvertSpellSlotProcedure:                      {playerAction, "a sorcerer's player converts a slot of their own combatant"},
	playv1connect.ResourceServiceCreateSpellSlotProcedure:                       {playerAction, "a sorcerer's player makes a slot with their own combatant"},
	playv1connect.ResourceServiceGiveBardicInspirationProcedure:                 {playerAction, "a bard's player gives a die with their own combatant"},
	playv1connect.ResourceServiceGiveBardicInspirationOutsideProcedure:          {playerAction, "a bard's player gives a die to another character of the party with their own character, out of a combat"},
	playv1connect.ResourceServiceSpendHitDiceProcedure:                          {playerAction, "a player spends a hit die of their own character"},
	playv1connect.ResourceServiceUseArcaneRecoveryProcedure:                     {playerAction, "a wizard's player recovers slots of their own character"},
	playv1connect.ResourceServiceUseNaturalRecoveryProcedure:                    {playerAction, "a Land druid's player recovers slots of their own character"},
	playv1connect.ResourceServiceTakeRestProcedure:                              {masterWrite, masterOnlyWhy},
	playv1connect.ResourceServiceUseLayOnHandsProcedure:                         {playerAction, "a paladin's player touches a creature with their own combatant"},
	playv1connect.TableScreenServiceSetTableScreenProcedure:                     {masterWrite, masterOnlyWhy},
	playv1connect.TableScreenServiceWatchTableScreenProcedure:                   {streamed, "the master's TV tab; it holds no data, every event is a hint to read GetTableScreen again (the stream test, stream_test.go)"},
	playv1connect.RevivifyServiceConfirmRevivifyTimeProcedure:                   {masterWriteHidden, revivifyHiddenWhy},
	playv1connect.RevivifyServicePreviewRevivifyProcedure:                       {playerAction, "a player previews who their own caster could revive; the lists it holds are the revivify tests' (RN-10)"},
	playv1connect.RevivifyServiceRequestRevivifyProcedure:                       {playerAction, "a player casts Revivify outside a combat with their own character"},
	playv1connect.RevivifyServiceSetRevivifyBlockedProcedure:                    {masterWrite, masterOnlyWhy},
	playv1connect.ReadyServiceReadyActionProcedure:                              {playerAction, "a player readies an action with their own combatant; the trigger is the master's and theirs (ready_test.go)"},
	playv1connect.ReadyServiceCancelReadiedProcedure:                            {playerAction, "a player gives up the readied action of their own combatant"},
	playv1connect.ReadyServiceFireReadiedProcedure:                              {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceAddMilestoneProcedure:                {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceAwardXPProcedure:                     {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceGiveMilestoneToProcedure:             {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceMarkMilestoneProcedure:               {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceMarkMilestoneReachedProcedure:        {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceMoveMilestoneProcedure:               {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceRemoveMilestoneProcedure:             {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceUndoLastXPAwardProcedure:             {masterWrite, masterOnlyWhy},
	progressionv1connect.ProgressionServiceUpdateMilestoneProcedure:             {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceArchiveTableEntryProcedure:                {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceCreateTableEntryProcedure:                 {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceImportTableContentProcedure:               {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceSetOptionSwitchesProcedure:                {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceUnarchiveTableEntryProcedure:              {masterWrite, masterOnlyWhy},
	rulesv1connect.TableContentServiceUpdateTableEntryProcedure:                 {masterWrite, masterOnlyWhy},
	systemv1connect.SystemServiceGetServerInfoProcedure:                         {notACampaignCall, "the server's version: no campaign data"},
}
