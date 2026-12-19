package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newTestStore(t *testing.T) ParcelStore {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "tracker.db")

	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	_, err = db.Exec(`
		CREATE TABLE parcel (
			number INTEGER PRIMARY KEY AUTOINCREMENT,
			client INTEGER NOT NULL,
			status TEXT NOT NULL,
			address TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`)

	require.NoError(t, err)

	return NewParcelStore(db)
}

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func TestAddGetDelete(t *testing.T) {
	store := newTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Positive(t, id)

	parcel.Number = id

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, storedParcel)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
	store := newTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)

	newAddress := "new test address"

	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, storedParcel.Address)
}

func TestSetStatus(t *testing.T) {
	store := newTestStore(t)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, storedParcel.Status)

	err = store.SetStatus(id, ParcelStatusDelivered)
	require.NoError(t, err)

	storedParcel, err = store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusDelivered, storedParcel.Status)
}

func TestGetByClient(t *testing.T) {
	store := newTestStore(t)

	var expected []Parcel

	for i := 0; i < 3; i++ {
		parcel := getTestParcel()

		id, err := store.Add(parcel)
		require.NoError(t, err)

		parcel.Number = id
		expected = append(expected, parcel)
	}

	otherParcel := getTestParcel()
	otherParcel.Client = 2000

	_, err := store.Add(otherParcel)
	require.NoError(t, err)

	parcels, err := store.GetByClient(1000)
	require.NoError(t, err)
	require.Len(t, parcels, 3)
	require.ElementsMatch(t, expected, parcels)

	emptyParcels, err := store.GetByClient(3000)
	require.NoError(t, err)
	require.Empty(t, emptyParcels)
}

func TestSetAddressForbidden(t *testing.T) {
	statuses := []string{
		ParcelStatusSent,
		ParcelStatusDelivered,
	}

	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			store := newTestStore(t)
			parcel := getTestParcel()

			id, err := store.Add(parcel)
			require.NoError(t, err)

			err = store.SetStatus(id, status)
			require.NoError(t, err)

			err = store.SetAddress(id, "forbidden address")
			require.NoError(t, err)

			storedParcel, err := store.Get(id)
			require.NoError(t, err)
			require.Equal(t, parcel.Address, storedParcel.Address)
		})
	}
}

func TestDeleteForbidden(t *testing.T) {
	statuses := []string{
		ParcelStatusSent,
		ParcelStatusDelivered,
	}

	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			store := newTestStore(t)
			parcel := getTestParcel()

			id, err := store.Add(parcel)
			require.NoError(t, err)

			err = store.SetStatus(id, status)
			require.NoError(t, err)

			err = store.Delete(id)
			require.NoError(t, err)

			storedParcel, err := store.Get(id)
			require.NoError(t, err)
			require.Equal(t, id, storedParcel.Number)
			require.Equal(t, status, storedParcel.Status)
		})
	}
}
