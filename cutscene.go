package Robert

type CutsceneStep struct {
	// chronological order of each step in the cutscene
	Order int
	// This can be used to identify the cutscene.
	// For an example, the cutscene name.
	ID string
	// This is meant to explain which variety of cutscene it is.
	CutSceneType string
	// This is to choose the action a character will take whether it be moving in a direction or Something else
	// I have not yet decided
	CharactersActionType string
	// This is meant to put the dialogue into the sequence itself
	Dialogue string
	// this is so I can make sure that the dialogue isn't always showing
	DialogueVisible bool
	// This is meant so I can determine which character might get affected by each little action that is chosen
	Target string
	// I'm 30% unsure of what this thing is even really meant to do
	// but I'm keeping it for just in case like a fallback option
	Param interface{}
	// I have no idea what this is meant for anymore
	IsVisible bool
	// This is meant to make it where the cutscene can be skipped
	ShouldSkipCutscene bool
	// This is meant to determine how long each section of the cutscene can be active for
	DurationMs int64
	// This is meant for when the player chooses to manually and the duration of each section of the cutscene
	ManualDurationEnd bool
	// These two speak for themselves I think
	ForceChosenCharacterAnimation string
	ForceChosenCharacterDirection string
	// This marks the end of the cutscene and it is also meant to be making sure that I want to have to make the cutscene player so
	// I can very easily just be making it play until it reaches the end point where it will be able to determine which one is the end point easily
	EndPoint bool
}
